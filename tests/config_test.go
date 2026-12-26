package tests

import (
	"slices"
	"strings"
	"testing"

	"main/internal/config"
)

func setConfigEnv(t *testing.T, values map[string]string) {
	t.Helper()
	for _, key := range []string{"JWT_SECRET", "SWAGGER_ENABLED", "CORS_ALLOWED_ORIGINS", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE"} {
		t.Setenv(key, values[key])
	}
}

func TestConfigDefaults(t *testing.T) {
	setConfigEnv(t, map[string]string{"JWT_SECRET": testJWTSecret, "DB_HOST": "db"})

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.HTTP.Swagger || !slices.Equal(cfg.HTTP.AllowedOrigins, []string{"*"}) {
		t.Fatalf("http = %+v", cfg.HTTP)
	}
	if cfg.DB.Host != "db" || cfg.DB.Port != "5432" || cfg.DB.SSLMode != "prefer" {
		t.Fatalf("db = %+v", cfg.DB)
	}
	if string(cfg.App.JWTSecret) != testJWTSecret {
		t.Fatalf("jwt secret = %q", cfg.App.JWTSecret)
	}
}

func TestConfigParsesOrigins(t *testing.T) {
	setConfigEnv(t, map[string]string{"JWT_SECRET": testJWTSecret, "CORS_ALLOWED_ORIGINS": "https://a.example, https://b.example", "SWAGGER_ENABLED": "false"})

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Swagger || !slices.Equal(cfg.HTTP.AllowedOrigins, []string{"https://a.example", "https://b.example"}) {
		t.Fatalf("http = %+v", cfg.HTTP)
	}
}

func TestConfigRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"missing secret", map[string]string{}, "JWT_SECRET"},
		{"short secret", map[string]string{"JWT_SECRET": "short"}, "JWT_SECRET"},
		{"invalid swagger flag", map[string]string{"JWT_SECRET": testJWTSecret, "SWAGGER_ENABLED": "maybe"}, "SWAGGER_ENABLED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setConfigEnv(t, tc.env)
			if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want mention of %s", err, tc.want)
			}
		})
	}
}
