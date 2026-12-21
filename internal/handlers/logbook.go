package handlers

import (
	"net/http"

	"main/internal/domain"
)

// @Summary  Iniciar sessão de treino
// @Tags     Logbook
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    workout_id path int true "workout ID"
// @Param    data body domain.SessionCreate true "input"
// @Success  201 {object} domain.Session
// @Router   /workout/{workout_id}/session [post]
func (h *Handler) startSession(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "workout_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.SessionCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	session, err := h.service.StartSession(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, session)
}

// @Summary  Registrar série executada
// @Tags     Logbook
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    session_id path int true "session ID"
// @Param    data body domain.SessionSetCreate true "input"
// @Success  201 {object} domain.SessionSet
// @Router   /session/{session_id}/set [post]
func (h *Handler) logSessionSet(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "session_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.SessionSetCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	set, err := h.service.LogSessionSet(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, set)
}

// @Summary  Finalizar sessão
// @Tags     Logbook
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    session_id path int true "session ID"
// @Param    data body domain.SessionFinish true "input"
// @Success  200 {object} domain.Session
// @Router   /session/{session_id}/finish [post]
func (h *Handler) finishSession(w http.ResponseWriter, r *http.Request) {
	ids, err := h.pathIDs(r, "session_id")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var in domain.SessionFinish
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	session, err := h.service.FinishSession(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, session)
}
