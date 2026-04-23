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

func NotFoundResponse(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusNotFound)
}

func JsonResponse[T any](w http.ResponseWriter, content T) {
	jsonData, err := json.MarshalIndent(content, "", "	")
	if err != nil {
		log.Fatal(err)
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func ReadBody[T any](r *http.Request, target *T) {
	err := json.NewDecoder(r.Body).Decode(target)
	if err != nil {
		log.Fatal(err)
	}
}

func (h Handler) Register(m *mux.Router) {
	m.HandleFunc("/program/", h.CreateNewProgram).Methods("POST")
	m.HandleFunc("/program/{id}/training-block", h.CreateTrainingBlock).Methods("POST")
}

// ListAccounts  godoc
// @Summary      Criar novo programa
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        data body domain.ProgramCreate true "input"
// @Router       /program [post]
func (h Handler) CreateNewProgram(w http.ResponseWriter, r *http.Request) {
	var program domain.ProgramCreate
	ReadBody(r, &program)

	p := h.service.CreateProgram(program)
	JsonResponse(w, p)
}

// ListAccounts  godoc
// @Summary      Criar novo bloco
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        id path int true "program ID"
// @Param        data body domain.TrainingBlockCreate true "input"
// @Router       /program/{id}/training-block [post]
func (h Handler) CreateTrainingBlock(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	p := h.service.GetProgramById(params["id"])
	if p == (domain.Program{}) {
		NotFoundResponse(w)
		return
	}

	var t domain.TrainingBlockCreate
	ReadBody(r, &t)

	training_block := h.service.CreateTrainingBlock(t, p)
	JsonResponse(w, training_block)
}
