package internal

import (
	"encoding/json"
	"log"
	"main/internal/domain"
	"net/http"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type Handler struct {
	service Service
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{service: *NewService(db)}
}

func Response(w http.ResponseWriter, content []byte) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusOK)
	w.Write(content)
}

func (h Handler) Register(m *mux.Router) {
	m.HandleFunc("/programa", h.CreateNewProgram).Methods("POST")
}

// ListAccounts  godoc
// @Summary      Criar novo programa
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        data body domain.ProgramCreate true "input"
// @Router       /programa [post]
func (h Handler) CreateNewProgram(w http.ResponseWriter, r *http.Request) {
	var program domain.ProgramCreate
	err := json.NewDecoder(r.Body).Decode(&program)
	if err != nil {
		log.Fatal(err)
	}

	p := h.service.CreateProgram(program)
	jsonData, err := json.MarshalIndent(p, "", "	")
	if err != nil {
		log.Fatal(err)
	}

	Response(w, jsonData)
}
