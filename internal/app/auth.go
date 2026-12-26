package app

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"main/internal/db"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	accessTokenType  = "access"
	refreshTokenType = "refresh"
	accessTokenTTL   = time.Hour
	refreshTokenTTL  = 7 * 24 * time.Hour
	passwordHashCost = 12
	minPasswordChars = 8
	maxPasswordBytes = 72
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.]{3,30}$`)

type AuthService struct {
	base
	dummyHash []byte
}

func newAuthService(shared base) (*AuthService, error) {
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("dummy password for unknown users"), passwordHashCost)
	if err != nil {
		return nil, err
	}
	return &AuthService{base: shared, dummyHash: dummyHash}, nil
}

type User struct {
	ID        int32  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type UserCreate struct {
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Password  string `json:"password"`
}

type UserLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenRefresh struct {
	RefreshToken string `json:"refresh_token"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type tokenClaims struct {
	Type string `json:"type"`
	jwt.RegisteredClaims
}

func (u *UserCreate) validate() error {
	u.Username = strings.TrimSpace(u.Username)
	u.FirstName = strings.TrimSpace(u.FirstName)
	u.LastName = strings.TrimSpace(u.LastName)

	switch {
	case !usernamePattern.MatchString(u.Username):
		return ErrInvalidInput.New("invalid_username", "username must have 3 to 30 letters, digits, '_' or '.'")
	case u.FirstName == "":
		return ErrInvalidInput.New("first_name_required", "first_name is required")
	case u.LastName == "":
		return ErrInvalidInput.New("last_name_required", "last_name is required")
	case strings.TrimSpace(u.Password) == "":
		return ErrInvalidInput.New("password_blank", "password must not be blank")
	case utf8.RuneCountInString(u.Password) < minPasswordChars:
		return ErrInvalidInput.New("password_too_short", "password must have at least %d characters", minPasswordChars)
	case len(u.Password) > maxPasswordBytes:
		return ErrInvalidInput.New("password_too_long", "password must have at most %d bytes", maxPasswordBytes)
	}
	return nil
}

func (s *AuthService) Register(ctx context.Context, in UserCreate) (User, error) {
	if err := in.validate(); err != nil {
		return User{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), passwordHashCost)
	if err != nil {
		return User{}, err
	}

	row, err := s.queries.CreateUser(ctx, db.CreateUserParams{
		Username:     in.Username,
		FirstName:    in.FirstName,
		LastName:     in.LastName,
		PasswordHash: string(hash),
	})
	if err != nil {
		err = s.translate(err)
		if errors.Is(err, ErrConflict) {
			return User{}, ErrConflict.New("username_taken", "username %q is already taken", in.Username)
		}
		return User{}, err
	}
	return s.toUser(row), nil
}

func (s *AuthService) Login(ctx context.Context, in UserLogin) (TokenPair, error) {
	row, err := s.queries.GetUserByUsername(ctx, strings.TrimSpace(in.Username))
	if errors.Is(err, pgx.ErrNoRows) {
		bcrypt.CompareHashAndPassword(s.dummyHash, []byte(in.Password))
		return TokenPair{}, s.invalidCredentials()
	}
	if err != nil {
		return TokenPair{}, s.translate(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(row.PasswordHash), []byte(in.Password)) != nil {
		return TokenPair{}, s.invalidCredentials()
	}
	return s.issueTokenPair(row.ID)
}

func (s *AuthService) Refresh(ctx context.Context, in TokenRefresh) (TokenPair, error) {
	userID, err := s.parseToken(in.RefreshToken, refreshTokenType)
	if err != nil {
		return TokenPair{}, err
	}
	if _, err := s.queries.GetUser(ctx, userID); errors.Is(err, pgx.ErrNoRows) {
		return TokenPair{}, s.invalidToken()
	} else if err != nil {
		return TokenPair{}, s.translate(err)
	}
	return s.issueTokenPair(userID)
}

func (s *AuthService) Authenticate(accessToken string) (int32, error) {
	return s.parseToken(accessToken, accessTokenType)
}

func (s *AuthService) GetUser(ctx context.Context, userID int32) (User, error) {
	row, err := s.queries.GetUser(ctx, userID)
	if err != nil {
		return User{}, s.translate(err)
	}
	return s.toUser(row), nil
}

func (s *AuthService) issueTokenPair(userID int32) (TokenPair, error) {
	access, err := s.signToken(userID, accessTokenType, accessTokenTTL)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := s.signToken(userID, refreshTokenType, refreshTokenTTL)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *AuthService) signToken(userID int32, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := tokenClaims{
		Type: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(int(userID)),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.config.JWTSecret)
}

func (s *AuthService) parseToken(raw, wantType string) (int32, error) {
	var claims tokenClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) {
		return s.config.JWTSecret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil || claims.Type != wantType {
		return 0, s.invalidToken()
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 32)
	if err != nil {
		return 0, s.invalidToken()
	}
	return int32(userID), nil
}

func (s *AuthService) toUser(row db.User) User {
	return User{ID: row.ID, Username: row.Username, FirstName: row.FirstName, LastName: row.LastName}
}

func (s *AuthService) invalidCredentials() error {
	return ErrUnauthorized.New("invalid_credentials", "invalid username or password")
}

func (s *AuthService) invalidToken() error {
	return ErrUnauthorized.New("invalid_token", "invalid or expired token")
}
