package handlers

import (
	"net/http"

	"main/internal/app"
)

// @Summary  Listar programas
// @Tags     Programa
// @Security BearerAuth
// @Produce  json
// @Success  200 {array} app.ProgramSummary
// @Router   /program [get]
func (h *Handler) listPrograms(w http.ResponseWriter, r *http.Request) error {
	programs, err := h.plan.ListPrograms(r.Context(), h.userID(r))
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, programs)
	return nil
}

// @Summary  Detalhar programa
// @Tags     Programa
// @Security BearerAuth
// @Produce  json
// @Param    id path int true "program ID"
// @Success  200 {object} app.ProgramDetail
// @Router   /program/{id} [get]
func (h *Handler) getProgram(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id")
	if err != nil {
		return err
	}
	program, err := h.plan.GetProgramDetail(r.Context(), h.userID(r), ids[0])
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, program)
	return nil
}

// @Summary  Criar programa
// @Tags     Programa
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    data body app.ProgramCreate true "input"
// @Success  201 {object} app.Program
// @Router   /program [post]
func (h *Handler) createProgram(w http.ResponseWriter, r *http.Request) error {
	var in app.ProgramCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	program, err := h.plan.CreateProgram(r.Context(), h.userID(r), in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, program)
	return nil
}

// @Summary  Criar bloco
// @Tags     Programa
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    id   path int true "program ID"
// @Param    data body app.TrainingBlockCreate true "input"
// @Success  201 {object} app.TrainingBlock
// @Router   /program/{id}/training-block [post]
func (h *Handler) createTrainingBlock(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id")
	if err != nil {
		return err
	}
	var in app.TrainingBlockCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	block, err := h.plan.CreateTrainingBlock(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, block)
	return nil
}

// @Summary  Criar semana
// @Tags     Programa
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    id                path int true "program ID"
// @Param    training_block_id path int true "training block ID"
// @Param    data body app.TrainingWeekCreate true "input"
// @Success  201 {object} app.TrainingWeek
// @Router   /program/{id}/training-block/{training_block_id}/week [post]
func (h *Handler) createTrainingWeek(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id")
	if err != nil {
		return err
	}
	var in app.TrainingWeekCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	week, err := h.plan.CreateTrainingWeek(r.Context(), h.userID(r), ids[0], ids[1], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, week)
	return nil
}

// @Summary      Criar treino
// @Description  Cria o treino e, numa mesma transação, os exercícios planejados de "exercises" (opcional). Se algum exercício falhar, nada é criado.
// @Tags         Programa
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id                path int true "program ID"
// @Param        training_block_id path int true "training block ID"
// @Param        week_id           path int true "training week ID"
// @Param        data body app.WorkoutCreate true "input"
// @Success      201 {object} app.Workout
// @Router       /program/{id}/training-block/{training_block_id}/week/{week_id}/workout [post]
func (h *Handler) createWorkout(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id", "week_id")
	if err != nil {
		return err
	}
	var in app.WorkoutCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	workout, err := h.plan.CreateWorkout(r.Context(), h.userID(r), ids[0], ids[1], ids[2], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, workout)
	return nil
}

// @Summary  Adicionar exercício planejado ao treino
// @Tags     Programa
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    workout_id path int true "workout ID"
// @Param    data body app.WorkoutExerciseCreate true "input"
// @Success  201 {object} app.WorkoutExercise
// @Router   /workout/{workout_id}/exercise [post]
func (h *Handler) addWorkoutExercise(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "workout_id")
	if err != nil {
		return err
	}
	var in app.WorkoutExerciseCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	planned, err := h.plan.AddWorkoutExercise(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, planned)
	return nil
}

// @Summary      Editar treino
// @Description  Substitui nome e foco. Se "exercises" vier no corpo, a lista substitui a atual: itens com id são atualizados, sem id são criados e os ausentes são removidos. Sem "exercises", os exercícios não mudam.
// @Tags         Programa
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        workout_id path int true "workout ID"
// @Param        data body app.WorkoutUpdate true "input"
// @Success      200 {object} app.WorkoutDetail
// @Router       /workout/{workout_id} [put]
func (h *Handler) updateWorkout(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "workout_id")
	if err != nil {
		return err
	}
	var in app.WorkoutUpdate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	workout, err := h.plan.UpdateWorkout(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, workout)
	return nil
}

// @Summary   Remover treino
// @Tags      Programa
// @Security  BearerAuth
// @Param     workout_id path int true "workout ID"
// @Success   204
// @Router    /workout/{workout_id} [delete]
func (h *Handler) deleteWorkout(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "workout_id")
	if err != nil {
		return err
	}
	if err := h.plan.DeleteWorkout(r.Context(), h.userID(r), ids[0]); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// @Summary      Remover semana
// @Description  Remove a semana com seus treinos e exercícios planejados. Sessões e séries registradas são mantidas, sem vínculo com o plano.
// @Tags         Programa
// @Security     BearerAuth
// @Param        id                path int true "program ID"
// @Param        training_block_id path int true "training block ID"
// @Param        week_id           path int true "training week ID"
// @Success      204
// @Router       /program/{id}/training-block/{training_block_id}/week/{week_id} [delete]
func (h *Handler) deleteTrainingWeek(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id", "week_id")
	if err != nil {
		return err
	}
	if err := h.plan.DeleteTrainingWeek(r.Context(), h.userID(r), ids[0], ids[1], ids[2]); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// @Summary      Replicar bloco
// @Description  Copia o bloco com suas semanas, treinos e exercícios para um bloco novo no fim do mesmo programa. Devolve o bloco novo completo.
// @Tags         Programa
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id                path int true "program ID"
// @Param        training_block_id path int true "training block ID"
// @Param        data body app.TrainingBlockCopy true "input"
// @Success      201 {object} app.TrainingBlockDetail
// @Router       /program/{id}/training-block/{training_block_id}/copy [post]
func (h *Handler) copyTrainingBlock(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id")
	if err != nil {
		return err
	}
	var in app.TrainingBlockCopy
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	block, err := h.plan.CopyTrainingBlock(r.Context(), h.userID(r), ids[0], ids[1], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, block)
	return nil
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
// @Param        data body app.TrainingWeekCopy true "input"
// @Success      201 {object} app.TrainingBlockDetail
// @Router       /program/{id}/training-block/{training_block_id}/week/{week_id}/copy [post]
func (h *Handler) copyTrainingWeek(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id", "week_id")
	if err != nil {
		return err
	}
	var in app.TrainingWeekCopy
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	block, err := h.plan.CopyTrainingWeek(r.Context(), h.userID(r), ids[0], ids[1], ids[2], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, block)
	return nil
}

// @Summary  Renomear programa
// @Tags     Programa
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    id   path int true "program ID"
// @Param    data body app.NameUpdate true "input"
// @Success  200 {object} app.Program
// @Router   /program/{id} [put]
func (h *Handler) renameProgram(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id")
	if err != nil {
		return err
	}
	var in app.NameUpdate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	program, err := h.plan.RenameProgram(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, program)
	return nil
}

// @Summary      Remover programa
// @Description  Remove o programa com seus blocos, semanas, treinos e exercícios planejados. Sessões e séries registradas são mantidas, sem vínculo com o plano.
// @Tags         Programa
// @Security     BearerAuth
// @Param        id path int true "program ID"
// @Success      204
// @Router       /program/{id} [delete]
func (h *Handler) deleteProgram(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id")
	if err != nil {
		return err
	}
	if err := h.plan.DeleteProgram(r.Context(), h.userID(r), ids[0]); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// @Summary  Renomear bloco
// @Tags     Programa
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    id                path int true "program ID"
// @Param    training_block_id path int true "training block ID"
// @Param    data body app.NameUpdate true "input"
// @Success  200 {object} app.TrainingBlock
// @Router   /program/{id}/training-block/{training_block_id} [put]
func (h *Handler) renameTrainingBlock(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id")
	if err != nil {
		return err
	}
	var in app.NameUpdate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	block, err := h.plan.RenameTrainingBlock(r.Context(), h.userID(r), ids[0], ids[1], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, block)
	return nil
}

// @Summary      Remover bloco
// @Description  Remove o bloco com suas semanas, treinos e exercícios planejados. Sessões e séries registradas são mantidas, sem vínculo com o plano.
// @Tags         Programa
// @Security     BearerAuth
// @Param        id                path int true "program ID"
// @Param        training_block_id path int true "training block ID"
// @Success      204
// @Router       /program/{id}/training-block/{training_block_id} [delete]
func (h *Handler) deleteTrainingBlock(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id")
	if err != nil {
		return err
	}
	if err := h.plan.DeleteTrainingBlock(r.Context(), h.userID(r), ids[0], ids[1]); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// @Summary      Reordenar blocos
// @Description  "ids" lista todos os blocos do programa, cada um uma vez, na nova ordem.
// @Tags         Programa
// @Security     BearerAuth
// @Accept       json
// @Param        id   path int true "program ID"
// @Param        data body app.OrderUpdate true "input"
// @Success      204
// @Router       /program/{id}/training-block/order [put]
func (h *Handler) reorderTrainingBlocks(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id")
	if err != nil {
		return err
	}
	var in app.OrderUpdate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	if err := h.plan.ReorderTrainingBlocks(r.Context(), h.userID(r), ids[0], in); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// @Summary  Renomear semana
// @Tags     Programa
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    id                path int true "program ID"
// @Param    training_block_id path int true "training block ID"
// @Param    week_id           path int true "training week ID"
// @Param    data body app.NameUpdate true "input"
// @Success  200 {object} app.TrainingWeek
// @Router   /program/{id}/training-block/{training_block_id}/week/{week_id} [put]
func (h *Handler) renameTrainingWeek(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id", "week_id")
	if err != nil {
		return err
	}
	var in app.NameUpdate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	week, err := h.plan.RenameTrainingWeek(r.Context(), h.userID(r), ids[0], ids[1], ids[2], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, week)
	return nil
}

// @Summary      Reordenar semanas
// @Description  "ids" lista todas as semanas do bloco, cada uma uma vez, na nova ordem.
// @Tags         Programa
// @Security     BearerAuth
// @Accept       json
// @Param        id                path int true "program ID"
// @Param        training_block_id path int true "training block ID"
// @Param        data body app.OrderUpdate true "input"
// @Success      204
// @Router       /program/{id}/training-block/{training_block_id}/week/order [put]
func (h *Handler) reorderTrainingWeeks(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id")
	if err != nil {
		return err
	}
	var in app.OrderUpdate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	if err := h.plan.ReorderTrainingWeeks(r.Context(), h.userID(r), ids[0], ids[1], in); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// @Summary      Reordenar treinos
// @Description  "ids" lista todos os treinos da semana, cada um uma vez, na nova ordem.
// @Tags         Programa
// @Security     BearerAuth
// @Accept       json
// @Param        id                path int true "program ID"
// @Param        training_block_id path int true "training block ID"
// @Param        week_id           path int true "training week ID"
// @Param        data body app.OrderUpdate true "input"
// @Success      204
// @Router       /program/{id}/training-block/{training_block_id}/week/{week_id}/workout/order [put]
func (h *Handler) reorderWorkouts(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "id", "training_block_id", "week_id")
	if err != nil {
		return err
	}
	var in app.OrderUpdate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	if err := h.plan.ReorderWorkouts(r.Context(), h.userID(r), ids[0], ids[1], ids[2], in); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
