package handlers

import (
	"context"
	"net/http"
	"strings"

	"main/internal/app"
)

type contextKey int

const userIDKey contextKey = iota

func (h *Handler) authenticate(next http.Handler) http.Handler {
	return h.handle(func(w http.ResponseWriter, r *http.Request) error {
		userID, err := h.bearerUserID(r)
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			return err
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey, userID)))
		return nil
	})
}

func (h *Handler) bearerUserID(r *http.Request) (int32, error) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		return 0, app.ErrUnauthorized.New("missing_token", "missing bearer token")
	}
	return h.auth.Authenticate(token)
}

func (h *Handler) userID(r *http.Request) int32 {
	return r.Context().Value(userIDKey).(int32)
}

// @Summary  Criar usuário
// @Tags     Auth
// @Accept   json
// @Produce  json
// @Param    data body app.UserCreate true "input"
// @Success  201 {object} app.User
// @Router   /auth/user [post]
func (h *Handler) register(w http.ResponseWriter, r *http.Request) error {
	var in app.UserCreate
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	user, err := h.auth.Register(r.Context(), in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusCreated, user)
	return nil
}

// @Summary  Login
// @Tags     Auth
// @Accept   json
// @Produce  json
// @Param    data body app.UserLogin true "input"
// @Success  200 {object} app.TokenPair
// @Router   /auth/login [post]
func (h *Handler) login(w http.ResponseWriter, r *http.Request) error {
	var in app.UserLogin
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	tokens, err := h.auth.Login(r.Context(), in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, tokens)
	return nil
}

// @Summary  Renovar tokens
// @Tags     Auth
// @Accept   json
// @Produce  json
// @Param    data body app.TokenRefresh true "input"
// @Success  200 {object} app.TokenPair
// @Router   /auth/refresh [post]
func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) error {
	var in app.TokenRefresh
	if err := h.decode(w, r, &in); err != nil {
		return err
	}
	tokens, err := h.auth.Refresh(r.Context(), in)
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, tokens)
	return nil
}

// @Summary   Usuário autenticado
// @Tags      Auth
// @Security  BearerAuth
// @Produce   json
// @Success   200 {object} app.User
// @Router    /me [get]
func (h *Handler) me(w http.ResponseWriter, r *http.Request) error {
	user, err := h.auth.GetUser(r.Context(), h.userID(r))
	if err != nil {
		return err
	}
	h.writeJSON(w, http.StatusOK, user)
	return nil
}
