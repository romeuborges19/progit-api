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
func (h Handler) ListExercises(w http.ResponseWriter, r *http.Request) {
	exercises, err := h.service.ListExercises()
	if err != nil {
		internal.InternalErrorResponse(w)
		return
	}
	internal.JsonResponse(w, exercises)
}

// ListAccounts  godoc
// @Summary      Criar novo exercício
// @Tags         Exercício
// @Accept       json
// @Produce      json
// @Param        data body domain.ExerciseCreate true "input"
// @Router       /exercise [post]
func (h Handler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	var e domain.ExerciseCreate
	internal.ReadBody(r, &e)

	exercise, err := h.service.CreateExercise(e)
	if err != nil {
		internal.InternalErrorResponse(w)
		return
	}
	internal.JsonResponse(w, exercise)
}
