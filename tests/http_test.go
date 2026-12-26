package tests

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"main/internal/app"
	"main/internal/handlers"
)

func TestEmptyListIsJSONArray(t *testing.T) {
	c := env.client(t)
	for _, path := range []string{"/program", "/exercise", "/muscle"} {
		resp := c.call(http.MethodGet, path, nil, http.StatusOK, nil)
		if got := strings.TrimSpace(string(resp.body)); got != "[]" {
			t.Errorf("GET %s = %s, want []", path, got)
		}
		if ct := resp.header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("GET %s Content-Type = %q", path, ct)
		}
	}
}

func TestRejectsBadRequests(t *testing.T) {
	c := env.client(t)
	cases := []struct {
		name, method, path string
		body               any
		want               int
		code               string
	}{
		{"malformed JSON", http.MethodPost, "/program", "{bad", http.StatusBadRequest, "invalid_json"},
		{"unknown field", http.MethodPost, "/program", `{"name":"P","id":9}`, http.StatusBadRequest, "invalid_json"},
		{"trailing JSON", http.MethodPost, "/program", `{"name":"P"}{"name":"Q"}`, http.StatusBadRequest, "invalid_json"},
		{"trailing garbage", http.MethodPost, "/program", `{"name":"P"} x`, http.StatusBadRequest, "invalid_json"},
		{"body too large", http.MethodPost, "/program", `{"name":"` + strings.Repeat("x", 1<<20) + `"}`, http.StatusRequestEntityTooLarge, "body_too_large"},
		{"blank name", http.MethodPost, "/program", `{"name":"  "}`, http.StatusBadRequest, "name_required"},
		{"non-numeric id", http.MethodPost, "/program/abc/training-block", `{"name":"B"}`, http.StatusBadRequest, "invalid_path_id"},
		{"zero id", http.MethodPost, "/program/0/training-block", `{"name":"B"}`, http.StatusBadRequest, "invalid_path_id"},
		{"missing program", http.MethodPost, "/program/999/training-block", `{"name":"B"}`, http.StatusNotFound, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c.callError(tc.method, tc.path, tc.body, tc.want, tc.code)
		})
	}
	var programs []app.Program
	c.call(http.MethodGet, "/program", nil, http.StatusOK, &programs)
	if len(programs) != 0 {
		t.Fatalf("rejected requests created %+v", programs)
	}
}

func TestDatabaseErrorsHideSchemaDetails(t *testing.T) {
	c := env.client(t)
	c.seedPlan()
	got := c.callError(http.MethodPost, "/workout/1/exercise", app.WorkoutExerciseCreate{ExerciseID: 999, ExerciseOrder: 1, Sets: 3, Reps: 5}, http.StatusBadRequest, "invalid_reference")
	for _, leak := range []string{"workout_exercises", "exercise_id", "999", "fkey"} {
		if strings.Contains(got.Error, leak) {
			t.Errorf("error %q exposes %q", got.Error, leak)
		}
	}
}

func TestConfiguredCORSAndSwagger(t *testing.T) {
	routes := handlers.New(env.services, handlers.Options{AllowedOrigins: []string{"https://app.example"}}).Routes()

	cases := []struct {
		origin, want string
	}{
		{"https://app.example", "https://app.example"},
		{"https://evil.example", ""},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodOptions, "/program", nil)
		req.Header.Set("Origin", tc.origin)
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tc.want {
			t.Errorf("origin %s: Access-Control-Allow-Origin = %q, want %q", tc.origin, got, tc.want)
		}
	}

	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /swagger/index.html with swagger disabled = %d, want 404", rec.Code)
	}
}

func TestCORSPreflight(t *testing.T) {
	c := env.client(t)
	resp := c.call(http.MethodOptions, "/workout/1/exercise", nil, http.StatusNoContent, nil)
	if got := resp.header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}
	resp = c.call(http.MethodGet, "/program", nil, http.StatusOK, nil)
	if got := resp.header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("GET Access-Control-Allow-Origin = %q", got)
	}
}

func TestLogsRequestsAndInternalErrors(t *testing.T) {
	c := env.client(t)
	var logs bytes.Buffer
	routes := handlers.New(env.services, handlers.Options{Logger: slog.New(slog.NewTextHandler(&logs, nil))}).Routes()

	req := httptest.NewRequest(http.MethodGet, "/program?page=1", nil)
	req.Header.Set("Authorization", "Bearer "+c.token)
	routes.ServeHTTP(httptest.NewRecorder(), req)
	if got := logs.String(); !strings.Contains(got, "msg=request method=GET path=/program status=200") {
		t.Errorf("request log = %q", got)
	}

	logs.Reset()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, req.WithContext(ctx))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("GET /program with canceled context = %d, want 500", rec.Code)
	}
	got := logs.String()
	for _, want := range []string{"level=ERROR", "path=/program", "context canceled", "status=500"} {
		if !strings.Contains(got, want) {
			t.Errorf("logs %q do not contain %q", got, want)
		}
	}
	if strings.Contains(got, c.token) {
		t.Errorf("logs expose the bearer token")
	}
}
