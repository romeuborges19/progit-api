package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"main/internal/app"
	"main/internal/db"
	"main/internal/handlers"

	"github.com/joho/godotenv"
)

const minJWTSecretBytes = 32

type Config struct {
	App  app.Config
	HTTP handlers.Options
	DB   db.Config
}

// Load reads the configuration from the environment, after loading .env when it exists.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("loading .env: %w", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < minJWTSecretBytes {
		return Config{}, fmt.Errorf("JWT_SECRET must be set with at least %d bytes", minJWTSecretBytes)
	}
	swagger, err := strconv.ParseBool(cmp.Or(os.Getenv("SWAGGER_ENABLED"), "true"))
	if err != nil {
		return Config{}, fmt.Errorf("SWAGGER_ENABLED must be true or false: %w", err)
	}

	return Config{
		App: app.Config{JWTSecret: []byte(jwtSecret)},
		HTTP: handlers.Options{
			AllowedOrigins: strings.Split(strings.ReplaceAll(cmp.Or(os.Getenv("CORS_ALLOWED_ORIGINS"), "*"), " ", ""), ","),
			Swagger:        swagger,
		},
		DB: db.Config{
			Host:     os.Getenv("DB_HOST"),
			Port:     cmp.Or(os.Getenv("DB_PORT"), "5432"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Name:     os.Getenv("DB_NAME"),
			SSLMode:  cmp.Or(os.Getenv("DB_SSLMODE"), "prefer"),
		},
	}, nil
}
