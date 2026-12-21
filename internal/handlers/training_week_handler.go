package handlers

import (
	"main/internal"
	"main/internal/domain"
	"net/http"
)

// ListAccounts  godoc
// @Summary      Criar nova semana
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        id path int true "program ID"
// @Param        training_block_id path int true "training block ID"
// @Param        data body domain.TrainingWeekCreate true "input"
// @Router       /program/{id}/training-block/{training_block_id}/week [post]
func (h Handler) createTrainingWeek(w http.ResponseWriter, r *http.Request) {
	programID, err := h.pathID(r, "id")
	if err != nil {
		h.respondError(w, err)
		return
	}
	blockID, err := h.pathID(r, "training_block_id")
	if err != nil {
		h.respondError(w, err)
		return
	}

	block, err := h.service.FindTrainingBlockWithProgram(r.Context(), blockID, programID)
	if err != nil {
		h.respondError(w, err)
		return
	}

	var week domain.TrainingWeekCreate
	if err := internal.ReadBody(r, &week); err != nil {
		h.respondError(w, err)
		return
	}

	trainingWeek, err := h.service.CreateTrainingWeek(r.Context(), week, block)
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusCreated, trainingWeek)
}
