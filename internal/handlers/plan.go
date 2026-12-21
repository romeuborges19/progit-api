package handlers

import (
	"net/http"

	"main/internal/domain"
)

// @Summary  Listar programas
// @Tags     Programa
// @Security BearerAuth
// @Produce  json
// @Success  200 {array} domain.Program
// @Router   /program [get]
func (h *Handler) listPrograms(w http.ResponseWriter, r *http.Request) {
	programs, err := h.service.ListPrograms(r.Context(), h.userID(r))
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, programs)
}

// @Summary  Detalhar programa
// @Tags     Programa
// @Security BearerAuth
// @Produce  json
// @Param    id path int true "program ID"
// @Success  200 {object} domain.ProgramDetail
// @Router   /program/{id} [get]
func (h *Handler) getProgram(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	program, err := h.service.GetProgramDetail(r.Context(), h.userID(r), ids[0])
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, program)
}

// @Summary  Criar programa
// @Tags     Programa
// @Security BearerAuth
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
	program, err := h.service.CreateProgram(r.Context(), h.userID(r), in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, program)
}

// @Summary  Criar bloco
// @Tags     Programa
// @Security BearerAuth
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
	block, err := h.service.CreateTrainingBlock(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, block)
}

// @Summary  Criar semana
// @Tags     Programa
// @Security BearerAuth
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
	week, err := h.service.CreateTrainingWeek(r.Context(), h.userID(r), ids[0], ids[1], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, week)
}

// @Summary  Criar treino
// @Tags     Programa
// @Security BearerAuth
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
	workout, err := h.service.CreateWorkout(r.Context(), h.userID(r), ids[0], ids[1], ids[2], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, workout)
}

// @Summary  Adicionar exercício planejado ao treino
// @Tags     Programa
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    workout_id path int true "workout ID"
// @Param    data body domain.WorkoutExerciseCreate true "input"
// @Success  201 {object} domain.WorkoutExercise
// @Router   /workout/{workout_id}/exercise [post]
func (h *Handler) addWorkoutExercise(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "workout_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.WorkoutExerciseCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	planned, err := h.service.AddWorkoutExercise(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, planned)
}

// @Summary      Editar treino
// @Description  Substitui nome e foco. Se "exercises" vier no corpo, a lista substitui a atual: itens com id são atualizados, sem id são criados e os ausentes são removidos. Sem "exercises", os exercícios não mudam.
// @Tags         Programa
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        workout_id path int true "workout ID"
// @Param        data body domain.WorkoutUpdate true "input"
// @Success      200 {object} domain.WorkoutDetail
// @Router       /workout/{workout_id} [put]
func (h *Handler) updateWorkout(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "workout_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.WorkoutUpdate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	workout, err := h.service.UpdateWorkout(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, workout)
}

// @Summary   Remover treino
// @Tags      Programa
// @Security  BearerAuth
// @Param     workout_id path int true "workout ID"
// @Success   204
// @Router    /workout/{workout_id} [delete]
func (h *Handler) deleteWorkout(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "workout_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	if err := h.service.DeleteWorkout(r.Context(), h.userID(r), ids[0]); err != nil {
		h.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// @Summary      Replicar semana
// @Description  Copia a semana com seus treinos e exercícios. Destino: o mesmo bloco (padrão), outro bloco do programa (training_block_id) ou um bloco novo (new_training_block). Devolve o bloco de destino completo.
// @Tags         Programa
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id                path int true "program ID"
// @Param        training_block_id path int true "training block ID"
// @Param        week_id           path int true "training week ID"
// @Param        data body domain.TrainingWeekCopy true "input"
// @Success      201 {object} domain.TrainingBlockDetail
// @Router       /program/{id}/training-block/{training_block_id}/week/{week_id}/copy [post]
func (h *Handler) copyTrainingWeek(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "id", "training_block_id", "week_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.TrainingWeekCopy
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	block, err := h.service.CopyTrainingWeek(r.Context(), h.userID(r), ids[0], ids[1], ids[2], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, block)
}
