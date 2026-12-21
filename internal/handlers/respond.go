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
	if err := decoder.Decode(target); err != nil && !errors.Is(err, io.EOF) {
		return domain.ErrInvalidInput.New("invalid_json", "invalid JSON body: %v", err)
	}
	return nil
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
