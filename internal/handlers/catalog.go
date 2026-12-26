package handlers

import (
	"net/http"

	"main/internal/app"
)

// @Summary  Listar exercícios
// @Tags     Catálogo
// @Security BearerAuth
// @Produce  json
// @Success  200 {array} app.Exercise
// @Router   /exercise [get]
func (h *Handler) listExercises(w http.ResponseWriter, r *http.Request) error {
	exercises, err := h.catalog.ListExercises(r.Context())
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
// @Param        data body app.ExerciseCreate true "input"
// @Success      201 {object} app.Exercise
// @Router       /exercise [post]
func (h *Handler) createExercise(w http.ResponseWriter, r *http.Request) error {
	var in app.ExerciseCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	exercise, err := h.catalog.CreateExercise(r.Context(), in)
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
// @Success  200 {array} app.Muscle
// @Router   /muscle [get]
func (h *Handler) listMuscles(w http.ResponseWriter, r *http.Request) error {
	muscles, err := h.catalog.ListMuscles(r.Context())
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
// @Param    data body app.MuscleCreate true "input"
// @Success  201 {object} app.Muscle
// @Router   /muscle [post]
func (h *Handler) createMuscle(w http.ResponseWriter, r *http.Request) error {
	var in app.MuscleCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	muscle, err := h.catalog.CreateMuscle(r.Context(), in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, muscle)
	return nil
}
