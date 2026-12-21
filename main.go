package main

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "main/docs"
	"main/internal/db"
	"main/internal/domain"
	"main/internal/handlers"

	"github.com/joho/godotenv"
)

// @title           Periodization API
// @version         1.0
// @description     Swagger for my periodization app

// @host      localhost:8082

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Bearer <access_token>

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatal("loading .env: ", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET must be set with at least 32 bytes")
	}
	swagger, err := strconv.ParseBool(cmp.Or(os.Getenv("SWAGGER_ENABLED"), "true"))
	if err != nil {
		log.Fatal("SWAGGER_ENABLED must be true or false: ", err)
	}
	options := handlers.Options{
		AllowedOrigins: strings.Split(strings.ReplaceAll(cmp.Or(os.Getenv("CORS_ALLOWED_ORIGINS"), "*"), " ", ""), ","),
		Swagger:        swagger,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbConfig := db.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     cmp.Or(os.Getenv("DB_PORT"), "5432"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
		SSLMode:  cmp.Or(os.Getenv("DB_SSLMODE"), "prefer"),
	}
	connectCtx, cancelConnect := context.WithTimeout(ctx, 10*time.Second)
	pool, err := db.Connect(connectCtx, dbConfig.URL())
	cancelConnect()
	if err != nil {
		log.Fatal("connecting to database: ", err)
	}
	defer pool.Close()

	service, err := domain.NewService(pool, []byte(jwtSecret))
	if err != nil {
		log.Fatal("creating service: ", err)
	}

	server := &http.Server{
		Addr:              ":8082",
		Handler:           handlers.New(service, options).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	log.Println("Server listening at", server.Addr)

	select {
	case err := <-serverErr:
		log.Fatal(err)
	case <-ctx.Done():
	}
	stop()

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelShutdown()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Println("shutting down:", err)
	}
}
