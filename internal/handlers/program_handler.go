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
func (h Handler) ListPrograms(w http.ResponseWriter, r *http.Request) {
	var program domain.ProgramCreate
	internal.ReadBody(r, &program)

	programs := h.service.ListPrograms()
	internal.JsonResponse(w, programs)
}

// ListAccounts  godoc
// @Summary      Criar novo programa
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        data body domain.ProgramCreate true "input"
// @Router       /program [post]
func (h Handler) CreateNewProgram(w http.ResponseWriter, r *http.Request) {
	var program domain.ProgramCreate
	internal.ReadBody(r, &program)

	p := h.service.CreateProgram(program)
	internal.JsonResponse(w, p)
}
