package handlers

import (
	"net/http"

	"main/internal/domain"
)

// @Summary  Listar exercícios
// @Tags     Catálogo
// @Security BearerAuth
// @Produce  json
// @Success  200 {array} domain.Exercise
// @Router   /exercise [get]
func (h *Handler) listExercises(w http.ResponseWriter, r *http.Request) error {
	exercises, err := h.service.ListExercises(r.Context())
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, exercises)
	return nil
}

// @Summary      Criar exercício
// @Description  O nome é único sem diferenciar maiúsculas de minúsculas; um nome repetido devolve 409 com code "exercise_already_exists".
// @Tags         Catálogo
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        data body domain.ExerciseCreate true "input"
// @Success      201 {object} domain.Exercise
// @Router       /exercise [post]
func (h *Handler) createExercise(w http.ResponseWriter, r *http.Request) error {
	var in domain.ExerciseCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	exercise, err := h.service.CreateExercise(r.Context(), in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, exercise)
	return nil
}

// @Summary  Listar músculos
// @Tags     Catálogo
// @Security BearerAuth
// @Produce  json
// @Success  200 {array} domain.Muscle
// @Router   /muscle [get]
func (h *Handler) listMuscles(w http.ResponseWriter, r *http.Request) error {
	muscles, err := h.service.ListMuscles(r.Context())
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, muscles)
	return nil
}

// @Summary  Criar músculo
// @Tags     Catálogo
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    data body domain.MuscleCreate true "input"
// @Success  201 {object} domain.Muscle
// @Router   /muscle [post]
func (h *Handler) createMuscle(w http.ResponseWriter, r *http.Request) error {
	var in domain.MuscleCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	muscle, err := h.service.CreateMuscle(r.Context(), in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, muscle)
	return nil
}
