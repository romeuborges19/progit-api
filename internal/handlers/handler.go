package handlers

import (
	"net/http"

	"main/internal/domain"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Handler struct {
	service *domain.Service
}

func New(service *domain.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() http.Handler {
	r := mux.NewRouter()

	r.HandleFunc("/program", h.listPrograms).Methods(http.MethodGet)
	r.HandleFunc("/program", h.createProgram).Methods(http.MethodPost)
	r.HandleFunc("/program/{id}/training-block", h.createTrainingBlock).Methods(http.MethodPost)
	r.HandleFunc("/program/{id}/training-block/{training_block_id}/week", h.createTrainingWeek).Methods(http.MethodPost)
	r.HandleFunc("/program/{id}/training-block/{training_block_id}/week/{week_id}/workout", h.createWorkout).Methods(http.MethodPost)
	r.HandleFunc("/workout/{workout_id}/set", h.createWorkoutSet).Methods(http.MethodPost)

	r.HandleFunc("/exercise", h.listExercises).Methods(http.MethodGet)
	r.HandleFunc("/exercise", h.createExercise).Methods(http.MethodPost)
	r.HandleFunc("/muscle", h.listMuscles).Methods(http.MethodGet)
	r.HandleFunc("/muscle", h.createMuscle).Methods(http.MethodPost)

	r.HandleFunc("/workout/{workout_id}/session", h.startSession).Methods(http.MethodPost)
	r.HandleFunc("/session/{session_id}/set", h.logSessionSet).Methods(http.MethodPost)
	r.HandleFunc("/session/{session_id}/finish", h.finishSession).Methods(http.MethodPost)

	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	return h.cors(r)
}

func (h *Handler) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
