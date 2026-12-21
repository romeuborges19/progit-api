package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"main/internal/domain"

	"github.com/gorilla/mux"
)

const maxBodyBytes = 1 << 20

var statusByKind = map[domain.Kind]int{
	domain.ErrNotFound:     http.StatusNotFound,
	domain.ErrInvalidInput: http.StatusBadRequest,
	domain.ErrConflict:     http.StatusConflict,
	domain.ErrUnauthorized: http.StatusUnauthorized,
	domain.ErrTooLarge:     http.StatusRequestEntityTooLarge,
}

type errorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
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
	var domainErr *domain.Error
	if errors.As(err, &domainErr) {
		if status, ok := statusByKind[domainErr.Kind]; ok {
			h.writeJSON(w, status, errorBody{Error: domainErr.Message, Code: domainErr.Code})
			return
		}
	}
	log.Println(err)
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
		return domain.ErrTooLarge.New("body_too_large", "request body must have at most %d bytes", tooLarge.Limit)
	}
	return domain.ErrInvalidInput.New("invalid_json", "invalid JSON body: %v", err)
}

func (h *Handler) pathIDs(r *http.Request, names ...string) ([]int32, error) {
	vars := mux.Vars(r)
	ids := make([]int32, 0, len(names))
	for _, name := range names {
		id, err := strconv.ParseInt(vars[name], 10, 32)
		if err != nil || id <= 0 {
			return nil, domain.ErrInvalidInput.New("invalid_path_id", "invalid %s", name)
		}
		ids = append(ids, int32(id))
	}
	return ids, nil
}
