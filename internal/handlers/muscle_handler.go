package handlers

import (
	"main/internal"
	"main/internal/domain"
	"net/http"
)

// ListAccounts  godoc
// @Summary      Criar novo músculo
// @Tags         Músculo
// @Accept       json
// @Produce      json
// @Param        data body domain.MuscleCreate true "input"
// @Router       /muscle [post]
func (h Handler) CreateMuscle(w http.ResponseWriter, r *http.Request) {
	var muscle domain.MuscleCreate
	internal.ReadBody(r, &muscle)
	m, err := h.service.CreateMuscle(muscle)
	if err != nil {
		internal.InternalErrorResponse(w)
		return
	}

	internal.JsonResponse(w, m)
}

// ListAccounts  godoc
// @Summary      Listar músculos
// @Tags         Músculo
// @Accept       json
// @Produce      json
// @Router       /muscle [get]
func (h Handler) ListMuscles(w http.ResponseWriter, r *http.Request) {
	muscles, err := h.service.ListMuscles()
	if err != nil {
		internal.InternalErrorResponse(w)
		return
	}
	internal.JsonResponse(w, muscles)
}
