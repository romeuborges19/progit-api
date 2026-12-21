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

	r.HandleFunc("/auth/user", h.register).Methods(http.MethodPost)
	r.HandleFunc("/auth/login", h.login).Methods(http.MethodPost)
	r.HandleFunc("/auth/refresh", h.refresh).Methods(http.MethodPost)
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	api := r.NewRoute().Subrouter()
	api.Use(h.authenticate)

	api.HandleFunc("/me", h.me).Methods(http.MethodGet)

	api.HandleFunc("/program", h.listPrograms).Methods(http.MethodGet)
	api.HandleFunc("/program", h.createProgram).Methods(http.MethodPost)
	api.HandleFunc("/program/{id}", h.getProgram).Methods(http.MethodGet)
	api.HandleFunc("/program/{id}/training-block", h.createTrainingBlock).Methods(http.MethodPost)
	api.HandleFunc("/program/{id}/training-block/{training_block_id}/week", h.createTrainingWeek).Methods(http.MethodPost)
	api.HandleFunc("/program/{id}/training-block/{training_block_id}/week/{week_id}/workout", h.createWorkout).Methods(http.MethodPost)
	api.HandleFunc("/program/{id}/training-block/{training_block_id}/week/{week_id}/copy", h.copyTrainingWeek).Methods(http.MethodPost)
	api.HandleFunc("/workout/{workout_id}", h.updateWorkout).Methods(http.MethodPut)
	api.HandleFunc("/workout/{workout_id}", h.deleteWorkout).Methods(http.MethodDelete)
	api.HandleFunc("/workout/{workout_id}/exercise", h.addWorkoutExercise).Methods(http.MethodPost)

	api.HandleFunc("/exercise", h.listExercises).Methods(http.MethodGet)
	api.HandleFunc("/exercise", h.createExercise).Methods(http.MethodPost)
	api.HandleFunc("/muscle", h.listMuscles).Methods(http.MethodGet)
	api.HandleFunc("/muscle", h.createMuscle).Methods(http.MethodPost)

	api.HandleFunc("/workout/{workout_id}/session", h.startSession).Methods(http.MethodPost)
	api.HandleFunc("/session/{session_id}/set", h.logSessionSet).Methods(http.MethodPost)
	api.HandleFunc("/session/{session_id}/finish", h.finishSession).Methods(http.MethodPost)

	return h.cors(r)
}

func (h *Handler) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
