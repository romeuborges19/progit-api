package internal

import (
	"encoding/json"
	"log"
	"net/http"
)

func NotFoundResponse(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusNotFound)
}

func JsonResponse[T any](w http.ResponseWriter, content T) {
	jsonData, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func InternalErrorResponse(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte("Erro interno"))
}

func ReadBody[T any](r *http.Request, target *T) {
	err := json.NewDecoder(r.Body).Decode(target)
	if err != nil {
		log.Fatal(err)
	}
}
