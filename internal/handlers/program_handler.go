package handlers

import (
	"main/internal"
	"main/internal/domain"
	"net/http"
)

// ListAccounts  godoc
// @Summary      Listar programas
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Router       /program [get]
func (h Handler) listPrograms(w http.ResponseWriter, r *http.Request) {
	programs, err := h.service.ListPrograms(r.Context())
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusOK, programs)
}

// ListAccounts  godoc
// @Summary      Criar novo programa
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        data body domain.ProgramCreate true "input"
// @Router       /program [post]
func (h Handler) createNewProgram(w http.ResponseWriter, r *http.Request) {
	var program domain.ProgramCreate
	if err := internal.ReadBody(r, &program); err != nil {
		h.respondError(w, err)
		return
	}

	p, err := h.service.CreateProgram(r.Context(), program)
	if err != nil {
		h.respondError(w, err)
		return
	}
	internal.JsonResponse(w, http.StatusCreated, p)
}
