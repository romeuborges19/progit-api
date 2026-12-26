package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"main/internal/app"

	"github.com/gorilla/mux"
)

const maxBodyBytes = 1 << 20

var statusByKind = map[app.Kind]int{
	app.ErrNotFound:     http.StatusNotFound,
	app.ErrInvalidInput: http.StatusBadRequest,
	app.ErrConflict:     http.StatusConflict,
	app.ErrUnauthorized: http.StatusUnauthorized,
	app.ErrTooLarge:     http.StatusRequestEntityTooLarge,
}

type errorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, body any) {
	data, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		h.logger.Error("encoding response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data)
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *app.Error
	if errors.As(err, &appErr) {
		if status, ok := statusByKind[appErr.Kind]; ok {
			h.writeJSON(w, status, errorBody{Error: appErr.Message, Code: appErr.Code})
			return
		}
	}
	h.logger.ErrorContext(r.Context(), "internal error", "method", r.Method, "path", r.URL.Path, "error", err)
	h.writeJSON(w, http.StatusInternalServerError, errorBody{Error: "internal error", Code: "internal"})
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(target)
	if err == nil {
		if _, trailing := decoder.Token(); !errors.Is(trailing, io.EOF) {
			err = errors.New("unexpected data after the JSON object")
		}
	}
	var tooLarge *http.MaxBytesError
	switch {
	case err == nil, errors.Is(err, io.EOF):
		return nil
	case errors.As(err, &tooLarge):
		return app.ErrTooLarge.New("body_too_large", "request body must have at most %d bytes", tooLarge.Limit)
	}
	return app.ErrInvalidInput.New("invalid_json", "invalid JSON body: %v", err)
}

func (h *Handler) pathIDs(r *http.Request, names ...string) ([]int32, error) {
	vars := mux.Vars(r)
	ids := make([]int32, 0, len(names))
	for _, name := range names {
		id, err := strconv.ParseInt(vars[name], 10, 32)
		if err != nil || id <= 0 {
			return nil, app.ErrInvalidInput.New("invalid_path_id", "invalid %s", name)
		}
		ids = append(ids, int32(id))
	}
	return ids, nil
}
