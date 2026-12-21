package handlers

import (
	"main/internal"
	"main/internal/domain"
	"net/http"
)

// ListAccounts  godoc
// @Summary      Listar exercícios
// @Tags         Exercício
// @Accept       json
// @Produce      json
// @Router       /exercise [get]
func (h Handler) listExercises(w http.ResponseWriter, r *http.Request) {
	exercises, err := h.service.ListExercises(r.Context())
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusOK, exercises)
}

// ListAccounts  godoc
// @Summary      Criar novo exercício
// @Tags         Exercício
// @Accept       json
// @Produce      json
// @Param        data body domain.ExerciseCreate true "input"
// @Router       /exercise [post]
func (h Handler) createExercise(w http.ResponseWriter, r *http.Request) {
	var e domain.ExerciseCreate
	if err := internal.ReadBody(r, &e); err != nil {
		h.respondError(w, err)
		return
	}

	exercise, err := h.service.CreateExercise(r.Context(), e)
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusCreated, exercise)
}
