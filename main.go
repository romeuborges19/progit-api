package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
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

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)
	pool, err := db.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatal("connecting to database: ", err)
	}
	defer pool.Close()

	server := &http.Server{
		Addr:              ":8082",
		Handler:           handlers.New(domain.NewService(pool, []byte(jwtSecret))).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Println("Server listening at", server.Addr)
	log.Fatal(server.ListenAndServe())
}
