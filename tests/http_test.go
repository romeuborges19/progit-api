package tests

import (
	"net/http"
	"strings"
	"testing"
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
	c.call(http.MethodGet, "/program", nil, http.StatusOK, nil)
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
