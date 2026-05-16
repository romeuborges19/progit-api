package handlers

import (
	"main/internal"
	"main/internal/domain"
	"net/http"

	"github.com/gorilla/mux"
)

// ListAccounts  godoc
// @Summary      Criar novo treino
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        id path int true "program ID"
// @Param        training_block_id path int true "training week ID"
// @Param        data body domain.WorkoutCreate true "input"
// @Router       /program/{id}/training-block/{training_block_id}/week/{week_id}/workout [post]
func (h Handler) CreateWorkout(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	week := h.service.FindTrainingWeekWithProgram(
		params["week_id"],
		params["training_block_id"],
		params["id"],
	)
	if week == (domain.TrainingWeek{}) {
		internal.NotFoundResponse(w)
		return
	}

	var workout domain.WorkoutCreate
	internal.ReadBody(r, &week)

	training_block := h.service.CreateWorkout(workout, week)
	internal.JsonResponse(w, training_block)
}

// ListAccounts  godoc
// @Summary      Listar músculos
// @Tags         Músculo
// @Accept       json
// @Produce      json
// @Param        data body domain.WorkoutExerciseCreate true "input"
// @Router       /workout/{id}/exercise [post]
func (h Handler) AddExerciseToWorkout(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	var we domain.WorkoutExerciseCreate
	ReadBody(r, &we)

	res, err := h.service.AddExerciseToWorkout(we, params["id"])
	if err != nil {
		InternalErrorResponse(w)
		return
	}
	JsonResponse(w, res)
}
