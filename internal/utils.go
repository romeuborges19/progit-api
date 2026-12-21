package internal

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func NotFoundResponse(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusNotFound)
}

func JsonResponse[T any](w http.ResponseWriter, status int, content T) {
	jsonData, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		log.Println("encoding response:", err)
		InternalErrorResponse(w)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(jsonData)
}

func BadRequestResponse(w http.ResponseWriter, message string) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusBadRequest)
	w.Write([]byte(message))
}

func InternalErrorResponse(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte("Erro interno"))
}

func ReadBody(r *http.Request, target any) error {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		return fmt.Errorf("%w: invalid JSON body: %v", ErrInvalidInput, err)
	}
	return nil
}
