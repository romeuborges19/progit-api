package server

import (
	"log"
	"main/internal/handlers"
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"gorm.io/gorm"
)

type Server struct {
	listenAddr string
	db         *gorm.DB
}

func (s *Server) Setup() error {
	m := mux.NewRouter()

	h := handlers.NewHandler(s.db)
	h.Register(m)

	m.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	log.Println("Server listening at", s.listenAddr)
	return http.ListenAndServe(s.listenAddr, m)
}

func NewServer(listenAddr string, db *gorm.DB) *Server {
	return &Server{listenAddr: listenAddr, db: db}
}
