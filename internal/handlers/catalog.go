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
func (h *Handler) listExercises(w http.ResponseWriter, r *http.Request) {
	exercises, err := h.service.ListExercises(r.Context())
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, exercises)
}

// @Summary  Criar exercício
// @Tags     Catálogo
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    data body domain.ExerciseCreate true "input"
// @Success  201 {object} domain.Exercise
// @Router   /exercise [post]
func (h *Handler) createExercise(w http.ResponseWriter, r *http.Request) {
	var in domain.ExerciseCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	exercise, err := h.service.CreateExercise(r.Context(), in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, exercise)
}

// @Summary  Listar músculos
// @Tags     Catálogo
// @Security BearerAuth
// @Produce  json
// @Success  200 {array} domain.Muscle
// @Router   /muscle [get]
func (h *Handler) listMuscles(w http.ResponseWriter, r *http.Request) {
	muscles, err := h.service.ListMuscles(r.Context())
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, muscles)
}

// @Summary  Criar músculo
// @Tags     Catálogo
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    data body domain.MuscleCreate true "input"
// @Success  201 {object} domain.Muscle
// @Router   /muscle [post]
func (h *Handler) createMuscle(w http.ResponseWriter, r *http.Request) {
	var in domain.MuscleCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	muscle, err := h.service.CreateMuscle(r.Context(), in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, muscle)
}
