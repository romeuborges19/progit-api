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
func (h Handler) createMuscle(w http.ResponseWriter, r *http.Request) {
	var muscle domain.MuscleCreate
	if err := internal.ReadBody(r, &muscle); err != nil {
		h.respondError(w, err)
		return
	}

	m, err := h.service.CreateMuscle(r.Context(), muscle)
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusCreated, m)
}

// ListAccounts  godoc
// @Summary      Listar músculos
// @Tags         Músculo
// @Accept       json
// @Produce      json
// @Router       /muscle [get]
func (h Handler) listMuscles(w http.ResponseWriter, r *http.Request) {
	muscles, err := h.service.ListMuscles(r.Context())
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusOK, muscles)
}
