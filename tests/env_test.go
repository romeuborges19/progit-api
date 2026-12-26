package tests

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"main/internal/app"
	"main/internal/db"
	"main/internal/handlers"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const (
	testPassword  = "correct horse"
	testJWTSecret = "test-secret-with-at-least-32-bytes!!"
)

type testEnv struct {
	dsn      string
	pool     *pgxpool.Pool
	sqlDB    *sql.DB
	migrator *goose.Provider
	services app.Services
	server   *httptest.Server
}

var env testEnv

func TestMain(m *testing.M) {
	env.dsn = os.Getenv("TEST_DATABASE_URL")
	if env.dsn == "" {
		fmt.Println("TEST_DATABASE_URL not set: skipping contract tests (run scripts/test.sh)")
		os.Exit(0)
	}
	if err := env.setup(); err != nil {
		fmt.Println("setup:", err)
		os.Exit(1)
	}
	code := m.Run()
	env.server.Close()
	env.sqlDB.Close()
	env.pool.Close()
	os.Exit(code)
}

func (e *testEnv) setup() error {
	ctx := context.Background()
	pool, err := db.Connect(ctx, e.dsn)
	if err != nil {
		return err
	}
	e.pool = pool

	var name string
	if err := pool.QueryRow(ctx, "SELECT current_database()").Scan(&name); err != nil {
		return err
	}
	if !strings.HasSuffix(name, "_test") {
		return fmt.Errorf("refusing to truncate database %q: its name must end with _test", name)
	}

	if err := e.migrate(ctx); err != nil {
		return err
	}
	services, err := app.New(pool, app.Config{JWTSecret: []byte(testJWTSecret)})
	if err != nil {
		return err
	}
	e.server = httptest.NewServer(handlers.New(services, handlers.Options{AllowedOrigins: []string{"*"}, Swagger: true}).Routes())
	e.services = services
	return nil
}

func (e *testEnv) migrate(ctx context.Context) error {
	sqlDB, err := sql.Open("pgx", e.dsn)
	if err != nil {
		return err
	}
	e.sqlDB = sqlDB

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, os.DirFS("../migrations"))
	if err != nil {
		return err
	}
	e.migrator = provider
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrating up: %w", err)
	}
	if _, err := provider.DownTo(ctx, 0); err != nil {
		return fmt.Errorf("migrating down: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrating up again: %w", err)
	}
	return nil
}

func (e *testEnv) client(t *testing.T) apiClient {
	t.Helper()
	_, err := e.pool.Exec(context.Background(), `
		TRUNCATE users, programs, training_blocks, training_weeks, workouts, workout_exercises,
		         sessions, session_sets, exercises, muscles, exercise_muscles
		RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatal(err)
	}
	return e.signedUp(t, "alice")
}

func (e *testEnv) signedUp(t *testing.T, username string) apiClient {
	t.Helper()
	c := apiClient{t: t, baseURL: e.server.URL}
	user := app.UserCreate{Username: username, FirstName: "Test", LastName: "User", Password: testPassword}
	c.call(http.MethodPost, "/auth/user", user, http.StatusCreated, nil)

	var tokens app.TokenPair
	c.call(http.MethodPost, "/auth/login", app.UserLogin{Username: username, Password: testPassword}, http.StatusOK, &tokens)
	c.token = tokens.AccessToken
	c.refreshToken = tokens.RefreshToken
	return c
}

type apiClient struct {
	t            *testing.T
	baseURL      string
	token        string
	refreshToken string
}

func (c apiClient) withToken(token string) apiClient {
	c.token = token
	return c
}

type apiResponse struct {
	header http.Header
	body   []byte
}

func (c apiClient) call(method, path string, body any, wantStatus int, out any) apiResponse {
	c.t.Helper()
	req, err := http.NewRequest(method, c.baseURL+path, c.encode(body))
	if err != nil {
		c.t.Fatal(err)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	if resp.StatusCode != wantStatus {
		c.t.Fatalf("%s %s: status %d, want %d; body: %s", method, path, resp.StatusCode, wantStatus, data)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			c.t.Fatalf("%s %s: decoding %s: %v", method, path, data, err)
		}
	}
	return apiResponse{header: resp.Header, body: data}
}

func (c apiClient) encode(body any) io.Reader {
	c.t.Helper()
	switch b := body.(type) {
	case nil:
		return nil
	case string:
		return strings.NewReader(b)
	default:
		data, err := json.Marshal(b)
		if err != nil {
			c.t.Fatal(err)
		}
		return bytes.NewReader(data)
	}
}

type apiError struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func (c apiClient) callError(method, path string, body any, wantStatus int, wantCode string) apiError {
	c.t.Helper()
	var got apiError
	c.call(method, path, body, wantStatus, &got)
	if got.Code != wantCode {
		c.t.Fatalf("%s %s: code %q, want %q; error: %s", method, path, got.Code, wantCode, got.Error)
	}
	return got
}
