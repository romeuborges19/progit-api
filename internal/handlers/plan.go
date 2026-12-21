package handlers

import (
	"net/http"

	"main/internal/domain"
)

// @Summary  Listar programas
// @Tags     Programa
// @Produce  json
// @Success  200 {array} domain.Program
// @Router   /program [get]
func (h *Handler) listPrograms(w http.ResponseWriter, r *http.Request) {
	programs, err := h.service.ListPrograms(r.Context())
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, programs)
}

// @Summary  Criar programa
// @Tags     Programa
// @Accept   json
// @Produce  json
// @Param    data body domain.ProgramCreate true "input"
// @Success  201 {object} domain.Program
// @Router   /program [post]
func (h *Handler) createProgram(w http.ResponseWriter, r *http.Request) {
	var in domain.ProgramCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	program, err := h.service.CreateProgram(r.Context(), in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, program)
}

// @Summary  Criar bloco
// @Tags     Programa
// @Accept   json
// @Produce  json
// @Param    id   path int true "program ID"
// @Param    data body domain.TrainingBlockCreate true "input"
// @Success  201 {object} domain.TrainingBlock
// @Router   /program/{id}/training-block [post]
func (h *Handler) createTrainingBlock(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.TrainingBlockCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	block, err := h.service.CreateTrainingBlock(r.Context(), ids[0], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, block)
}

// @Summary  Criar semana
// @Tags     Programa
// @Accept   json
// @Produce  json
// @Param    id                path int true "program ID"
// @Param    training_block_id path int true "training block ID"
// @Param    data body domain.TrainingWeekCreate true "input"
// @Success  201 {object} domain.TrainingWeek
// @Router   /program/{id}/training-block/{training_block_id}/week [post]
func (h *Handler) createTrainingWeek(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "id", "training_block_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.TrainingWeekCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	week, err := h.service.CreateTrainingWeek(r.Context(), ids[0], ids[1], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, week)
}

// @Summary  Criar treino
// @Tags     Programa
// @Accept   json
// @Produce  json
// @Param    id                path int true "program ID"
// @Param    training_block_id path int true "training block ID"
// @Param    week_id           path int true "training week ID"
// @Param    data body domain.WorkoutCreate true "input"
// @Success  201 {object} domain.Workout
// @Router   /program/{id}/training-block/{training_block_id}/week/{week_id}/workout [post]
func (h *Handler) createWorkout(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "id", "training_block_id", "week_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.WorkoutCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	workout, err := h.service.CreateWorkout(r.Context(), ids[0], ids[1], ids[2], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, workout)
}

// @Summary  Adicionar série planejada ao treino
// @Tags     Programa
// @Accept   json
// @Produce  json
// @Param    workout_id path int true "workout ID"
// @Param    data body domain.WorkoutSetCreate true "input"
// @Success  201 {object} domain.WorkoutSet
// @Router   /workout/{workout_id}/set [post]
func (h *Handler) createWorkoutSet(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "workout_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.WorkoutSetCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	set, err := h.service.CreateWorkoutSet(r.Context(), ids[0], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, set)
}
