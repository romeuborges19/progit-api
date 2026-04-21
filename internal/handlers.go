package internal

import (
	"net/http"

	"github.com/gorilla/mux"
)

type Handler struct{}

func NewControleHandler() *Handler {
	return &Handler{}
}

func (h Handler) Register(m *mux.Router) {
	m.HandleFunc("/programa", h.CreateNewProgram).Methods("POST")
}

func (h Handler) CreateNewProgram(w http.ResponseWriter, r *http.Request) {

}
