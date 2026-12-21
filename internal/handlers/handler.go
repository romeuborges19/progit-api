package handlers

import (
	"errors"
	"fmt"
	"log"
	"main/internal"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type Handler struct {
	service *internal.Service
}

func NewHandler(db *gorm.DB) Handler {
	service := internal.NewService(db)
	return Handler{service: &service}
}

func (h Handler) Register(m *mux.Router) {
	m.HandleFunc("/program", h.createNewProgram).Methods("POST")
	m.HandleFunc("/program", h.listPrograms).Methods("GET")

	m.HandleFunc("/program/{id}/training-block", h.createTrainingBlock).Methods("POST")
	m.HandleFunc("/program/{id}/training-block/{training_block_id}/week", h.createTrainingWeek).Methods("POST")
	m.HandleFunc("/program/{id}/training-block/{training_block_id}/week/{week_id}/workout", h.createWorkout).Methods("POST")

	m.HandleFunc("/workout/{workout_id}/exercise", h.addExerciseToWorkout).Methods("POST")

	m.HandleFunc("/exercise", h.listExercises).Methods("GET")
	m.HandleFunc("/exercise", h.createExercise).Methods("POST")

	m.HandleFunc("/muscle", h.listMuscles).Methods("GET")
	m.HandleFunc("/muscle", h.createMuscle).Methods("POST")
}

func (h Handler) pathID(r *http.Request, name string) (uint, error) {
	id, err := strconv.ParseUint(mux.Vars(r)[name], 10, 31)
	if err != nil {
		return 0, fmt.Errorf("%w: invalid %s", internal.ErrInvalidInput, name)
	}
	return uint(id), nil
}

func (h Handler) respondError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, internal.ErrNotFound):
		internal.NotFoundResponse(w)
	case errors.Is(err, internal.ErrInvalidInput):
		internal.BadRequestResponse(w, err.Error())
	default:
		log.Println(err)
		internal.InternalErrorResponse(w)
	}
}
