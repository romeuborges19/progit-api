package handlers

import (
	"net/http"

	"main/internal/app"
)

// @Summary  Iniciar sessão de treino
// @Tags     Logbook
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    workout_id path int true "workout ID"
// @Param    data body app.SessionCreate true "input"
// @Success  201 {object} app.Session
// @Router   /workout/{workout_id}/session [post]
func (h *Handler) startSession(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "workout_id")
	if err != nil {
		return err
	}
	var in app.SessionCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	session, err := h.logbook.StartSession(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, session)
	return nil
}

// @Summary  Registrar série executada
// @Tags     Logbook
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    session_id path int true "session ID"
// @Param    data body app.SessionSetCreate true "input"
// @Success  201 {object} app.SessionSet
// @Router   /session/{session_id}/set [post]
func (h *Handler) logSessionSet(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "session_id")
	if err != nil {
		return err
	}
	var in app.SessionSetCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	set, err := h.logbook.LogSessionSet(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, set)
	return nil
}

// @Summary  Finalizar sessão
// @Tags     Logbook
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    session_id path int true "session ID"
// @Param    data body app.SessionFinish true "input"
// @Success  200 {object} app.Session
// @Router   /session/{session_id}/finish [post]
func (h *Handler) finishSession(w http.ResponseWriter, r *http.Request) error {
	ids, err := h.pathIDs(r, "session_id")
	if err != nil {
		return err
	}
	var in app.SessionFinish
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	session, err := h.logbook.FinishSession(r.Context(), h.userID(r), ids[0], in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, session)
	return nil
}
