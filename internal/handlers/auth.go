package handlers

import (
	"context"
	"net/http"
	"strings"

	"main/internal/domain"
)

type contextKey int

const userIDKey contextKey = iota

func (h *Handler) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			h.writeError(w, domain.ErrUnauthorized.New("missing_token", "missing bearer token"))
			return
		}

		userID, err := h.service.Authenticate(token)
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			h.writeError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey, userID)))
	})
}

func (h *Handler) userID(r *http.Request) int32 {
	return r.Context().Value(userIDKey).(int32)
}

// @Summary  Criar usuário
// @Tags     Auth
// @Accept   json
// @Produce  json
// @Param    data body domain.UserCreate true "input"
// @Success  201 {object} domain.User
// @Router   /auth/user [post]
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var in domain.UserCreate
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	user, err := h.service.Register(r.Context(), in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, user)
}

// @Summary  Login
// @Tags     Auth
// @Accept   json
// @Produce  json
// @Param    data body domain.UserLogin true "input"
// @Success  200 {object} domain.TokenPair
// @Router   /auth/login [post]
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in domain.UserLogin
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	tokens, err := h.service.Login(r.Context(), in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, tokens)
}

// @Summary  Renovar tokens
// @Tags     Auth
// @Accept   json
// @Produce  json
// @Param    data body domain.TokenRefresh true "input"
// @Success  200 {object} domain.TokenPair
// @Router   /auth/refresh [post]
func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var in domain.TokenRefresh
	if err := h.decode(w, r, &in); err != nil {
		h.writeError(w, err)
		return
	}
	tokens, err := h.service.Refresh(r.Context(), in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, tokens)
}

// @Summary   Usuário autenticado
// @Tags      Auth
// @Security  BearerAuth
// @Produce   json
// @Success   200 {object} domain.User
// @Router    /me [get]
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.GetUser(r.Context(), h.userID(r))
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, user)
}
