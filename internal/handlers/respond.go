package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"main/internal/domain"

	"github.com/gorilla/mux"
)

const maxBodyBytes = 1 << 20

type errorBody struct {
	Error string `json:"error"`
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, body any) {
	data, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		log.Println("encoding response:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data)
}

func (h *Handler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		h.writeJSON(w, http.StatusNotFound, errorBody{err.Error()})
	case errors.Is(err, domain.ErrInvalidInput):
		h.writeJSON(w, http.StatusBadRequest, errorBody{err.Error()})
	case errors.Is(err, domain.ErrConflict):
		h.writeJSON(w, http.StatusConflict, errorBody{err.Error()})
	default:
		log.Println(err)
		h.writeJSON(w, http.StatusInternalServerError, errorBody{"internal error"})
	}
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: invalid JSON body: %v", domain.ErrInvalidInput, err)
	}
	return nil
}

func (h *Handler) pathIDs(r *http.Request, names ...string) ([]int32, error) {
	vars := mux.Vars(r)
	ids := make([]int32, 0, len(names))
	for _, name := range names {
		id, err := strconv.ParseInt(vars[name], 10, 32)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("%w: invalid %s", domain.ErrInvalidInput, name)
		}
		ids = append(ids, int32(id))
	}
	return ids, nil
}
