package handlers

import (
	"main/internal/domain"
	"net/http"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type Handler struct {
	service Service
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{service: *NewService(db)}
}

func (h Handler) Register(m *mux.Router) {
	m.HandleFunc("/program", h.CreateNewProgram).Methods("POST")
	m.HandleFunc("/program", h.ListPrograms).Methods("GET")

	m.HandleFunc("/program/{id}/training-block", h.CreateTrainingBlock).Methods("POST")
	m.HandleFunc("/program/{id}/training-block/{training_block_id}/week", h.CreateTrainingWeek).Methods("POST")
	m.HandleFunc("/program/{id}/training-block/{training_block_id}/week/{week_id}/workout", h.CreateWorkout).Methods("POST")

	m.HandleFunc("/workout/{workout_id}/exercise", h.AddExerciseToWorkout).Methods("POST")

	m.HandleFunc("/exercise", h.ListExercises).Methods("GET")
	m.HandleFunc("/exercise", h.CreateExercise).Methods("POST")

	m.HandleFunc("/muscle", h.ListMuscles).Methods("GET")
	m.HandleFunc("/muscle", h.CreateMuscle).Methods("POST")
}
