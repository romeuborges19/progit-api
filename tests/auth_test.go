package tests

import (
	"net/http"
	"strings"
	"testing"

	"main/internal/domain"
)

func TestRegister(t *testing.T) {
	c := env.client(t).withToken("")

	resp := c.call(http.MethodPost, "/auth/user", domain.UserCreate{
		Username: "bob.lifts", FirstName: " Bob ", LastName: "Silva", Password: testPassword,
	}, http.StatusCreated, nil)
	if strings.Contains(string(resp.body), "password") {
		t.Fatalf("register response leaks the password hash: %s", resp.body)
	}

	cases := []struct {
		name string
		body domain.UserCreate
		want int
		code string
	}{
		{"username taken ignoring case", domain.UserCreate{Username: "ALICE", FirstName: "A", LastName: "B", Password: testPassword}, http.StatusConflict, "username_taken"},
		{"invalid username", domain.UserCreate{Username: "a b", FirstName: "A", LastName: "B", Password: testPassword}, http.StatusBadRequest, "invalid_username"},
		{"blank first name", domain.UserCreate{Username: "carol", FirstName: " ", LastName: "B", Password: testPassword}, http.StatusBadRequest, "first_name_required"},
		{"blank last name", domain.UserCreate{Username: "carol", FirstName: "C", Password: testPassword}, http.StatusBadRequest, "last_name_required"},
		{"short password", domain.UserCreate{Username: "carol", FirstName: "C", LastName: "B", Password: "short"}, http.StatusBadRequest, "password_too_short"},
		{"long password", domain.UserCreate{Username: "carol", FirstName: "C", LastName: "B", Password: strings.Repeat("x", 73)}, http.StatusBadRequest, "password_too_long"},
		{"blank password", domain.UserCreate{Username: "carol", FirstName: "C", LastName: "B", Password: strings.Repeat(" ", 8)}, http.StatusBadRequest, "password_blank"},
		{"short multibyte password", domain.UserCreate{Username: "carol", FirstName: "C", LastName: "B", Password: "çççç"}, http.StatusBadRequest, "password_too_short"},
		{"first name too long", domain.UserCreate{Username: "carol", FirstName: strings.Repeat("a", 101), LastName: "B", Password: testPassword}, http.StatusBadRequest, "value_too_long"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c.callError(http.MethodPost, "/auth/user", tc.body, tc.want, tc.code)
		})
	}
}

func TestLoginAndMe(t *testing.T) {
	c := env.client(t)

	var me domain.User
	c.call(http.MethodGet, "/me", nil, http.StatusOK, &me)
	if me.Username != "alice" || me.FirstName != "Test" || me.LastName != "User" {
		t.Fatalf("me = %+v", me)
	}

	anon := c.withToken("")
	anon.call(http.MethodPost, "/auth/login", domain.UserLogin{Username: "ALICE", Password: testPassword}, http.StatusOK, nil)
	anon.callError(http.MethodPost, "/auth/login", domain.UserLogin{Username: "alice", Password: "wrong password"}, http.StatusUnauthorized, "invalid_credentials")
	anon.callError(http.MethodPost, "/auth/login", domain.UserLogin{Username: "nobody", Password: testPassword}, http.StatusUnauthorized, "invalid_credentials")
}

func TestRefresh(t *testing.T) {
	c := env.client(t)
	anon := c.withToken("")

	var tokens domain.TokenPair
	anon.call(http.MethodPost, "/auth/refresh", domain.TokenRefresh{RefreshToken: c.refreshToken}, http.StatusOK, &tokens)
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatalf("tokens = %+v", tokens)
	}
	c.withToken(tokens.AccessToken).call(http.MethodGet, "/me", nil, http.StatusOK, nil)

	anon.callError(http.MethodPost, "/auth/refresh", domain.TokenRefresh{RefreshToken: c.token}, http.StatusUnauthorized, "invalid_token")
	anon.callError(http.MethodPost, "/auth/refresh", domain.TokenRefresh{RefreshToken: "garbage"}, http.StatusUnauthorized, "invalid_token")
}

func TestProtectedRoutesRequireAccessToken(t *testing.T) {
	c := env.client(t)

	resp := c.withToken("").call(http.MethodGet, "/program", nil, http.StatusUnauthorized, nil)
	if resp.header.Get("WWW-Authenticate") != "Bearer" {
		t.Errorf("WWW-Authenticate = %q", resp.header.Get("WWW-Authenticate"))
	}
	c.withToken("").callError(http.MethodGet, "/program", nil, http.StatusUnauthorized, "missing_token")
	c.withToken("garbage").callError(http.MethodGet, "/program", nil, http.StatusUnauthorized, "invalid_token")
	c.withToken(c.refreshToken).callError(http.MethodGet, "/program", nil, http.StatusUnauthorized, "invalid_token")
}

func TestUsersOnlySeeTheirOwnData(t *testing.T) {
	alice := env.client(t)
	f := alice.seedPlan()
	alice.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 3, Reps: 8}, http.StatusCreated, nil)
	alice.call(http.MethodPost, "/workout/1/session", nil, http.StatusCreated, nil)
	if f.program.AuthorID != 1 {
		t.Fatalf("program author = %d, want 1", f.program.AuthorID)
	}

	bob := env.signedUp(t, "bob")
	var programs []domain.Program
	bob.call(http.MethodGet, "/program", nil, http.StatusOK, &programs)
	if len(programs) != 0 {
		t.Fatalf("bob sees %+v", programs)
	}

	set := domain.SessionSetCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, SetNumber: 1, Reps: 8, Weight: 50}
	cases := []struct {
		name, path string
		body       any
	}{
		{"block in someone else's program", "/program/1/training-block", domain.TrainingBlockCreate{Name: "B"}},
		{"week in someone else's block", "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "S"}},
		{"workout in someone else's week", "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "W"}},
		{"planned exercise in someone else's workout", "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: 1, ExerciseOrder: 2, Sets: 3, Reps: 8}},
		{"session on someone else's workout", "/workout/1/session", nil},
		{"set in someone else's session", "/session/1/set", set},
		{"finish someone else's session", "/session/1/finish", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bob.callError(http.MethodPost, tc.path, tc.body, http.StatusNotFound, "not_found")
		})
	}

	var session domain.Session
	alice.call(http.MethodPost, "/session/1/finish", nil, http.StatusOK, &session)
	if session.UserID != 1 {
		t.Fatalf("session = %+v", session)
	}
}
