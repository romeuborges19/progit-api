package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Server struct {
	listenAddr string
	db         *gorm.DB
}

func (s *Server) Setup() error {
	m := mux.NewRouter()

	m.HandleFunc("/programa")

	log.Println("Server listening at", s.listenAddr)
	return http.ListenAndServe(s.listenAddr, m)
}

func NewServer(listenAddr string, db *gorm.DB) *Server {
	return &Server{listenAddr: listenAddr, db: db}
}

func GetConn() *gorm.DB {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	return db
}

func main() {
	conn := GetConn()
	s := NewServer(":8082", conn)
	s.Setup()
}
