package handlers

import (
	"main/internal"
	"main/internal/domain"
	"net/http"
)

// ListAccounts  godoc
// @Summary      Criar novo bloco
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        id path int true "program ID"
// @Param        data body domain.TrainingBlockCreate true "input"
// @Router       /program/{id}/training-block [post]
func (h Handler) createTrainingBlock(w http.ResponseWriter, r *http.Request) {
	programID, err := h.pathID(r, "id")
	if err != nil {
		h.respondError(w, err)
		return
	}

	p, err := h.service.GetProgramById(r.Context(), programID)
	if err != nil {
		h.respondError(w, err)
		return
	}

	var t domain.TrainingBlockCreate
	if err := internal.ReadBody(r, &t); err != nil {
		h.respondError(w, err)
		return
	}

	trainingBlock, err := h.service.CreateTrainingBlock(r.Context(), t, p)
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusCreated, trainingBlock)
}
