package handlers

import (
	"main/internal"
	"main/internal/domain"
	"net/http"

	"github.com/gorilla/mux"
)

// ListAccounts  godoc
// @Summary      Criar nova semana
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        id path int true "program ID"
// @Param        training_block_id path int true "training week ID"
// @Param        data body domain.TrainingWeekCreate true "input"
// @Router       /program/{id}/training-block/{training_block_id}/week [post]
func (h Handler) CreateTrainingWeek(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	block := h.service.FindTrainingBlockWithProgram(params["training_block_id"], params["id"])
	if block == (domain.TrainingBlock{}) {
		internal.NotFoundResponse(w)
		return
	}

	var week domain.TrainingWeekCreate
	internal.ReadBody(r, &week)

	training_block := h.service.CreateTrainingWeek(week, block)
	internal.JsonResponse(w, training_block)
}
