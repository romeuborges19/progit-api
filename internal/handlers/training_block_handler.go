package handlers

import (
	"main/internal"
	"main/internal/domain"
	"net/http"

	"github.com/gorilla/mux"
)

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
		internal.NotFoundResponse(w)
		return
	}

	var t domain.TrainingBlockCreate
	internal.ReadBody(r, &t)

	training_block := h.service.CreateTrainingBlock(t, p)
	internal.JsonResponse(w, training_block)
}
