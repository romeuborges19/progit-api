package handlers

import (
	"main/internal"
	"main/internal/domain"
	"net/http"
)

// ListAccounts  godoc
// @Summary      Criar novo treino
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        id path int true "program ID"
// @Param        training_block_id path int true "training block ID"
// @Param        week_id path int true "training week ID"
// @Param        data body domain.WorkoutCreate true "input"
// @Router       /program/{id}/training-block/{training_block_id}/week/{week_id}/workout [post]
func (h Handler) createWorkout(w http.ResponseWriter, r *http.Request) {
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
	weekID, err := h.pathID(r, "week_id")
	if err != nil {
		h.respondError(w, err)
		return
	}

	week, err := h.service.FindTrainingWeekWithProgram(r.Context(), weekID, blockID, programID)
	if err != nil {
		h.respondError(w, err)
		return
	}

	var workout domain.WorkoutCreate
	if err := internal.ReadBody(r, &workout); err != nil {
		h.respondError(w, err)
		return
	}

	created, err := h.service.CreateWorkout(r.Context(), workout, week)
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusCreated, created)
}

// ListAccounts  godoc
// @Summary      Adicionar exercício ao treino
// @Tags         Treino
// @Accept       json
// @Produce      json
// @Param        workout_id path int true "workout ID"
// @Param        data body domain.WorkoutExerciseCreate true "input"
// @Router       /workout/{workout_id}/exercise [post]
func (h Handler) addExerciseToWorkout(w http.ResponseWriter, r *http.Request) {
	workoutID, err := h.pathID(r, "workout_id")
	if err != nil {
		h.respondError(w, err)
		return
	}

	var we domain.WorkoutExerciseCreate
	if err := internal.ReadBody(r, &we); err != nil {
		h.respondError(w, err)
		return
	}

	res, err := h.service.AddExerciseToWorkout(r.Context(), we, workoutID)
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusCreated, res)
}
