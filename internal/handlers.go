package internal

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
	m.HandleFunc("/program/", h.CreateNewProgram).Methods("POST")

	m.HandleFunc("/program/{id}/training-block", h.CreateTrainingBlock).Methods("POST")
	m.HandleFunc("/program/{id}/training-block/{training_block_id}/week", h.CreateTrainingWeek).Methods("POST")
	m.HandleFunc("/program/{id}/training-block/{training_block_id}/week/{week_id}/workout", h.CreateWorkout).Methods("POST")

	m.HandleFunc("/exercise", h.ListExercises).Methods("GET")
	m.HandleFunc("/exercise", h.CreateExercise).Methods("POST")

	m.HandleFunc("/muscle", h.ListMuscles).Methods("GET")
	m.HandleFunc("/muscle", h.CreateMuscle).Methods("POST")
}

// ListAccounts  godoc
// @Summary      Criar novo programa
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        data body domain.ProgramCreate true "input"
// @Router       /program [post]
func (h Handler) CreateNewProgram(w http.ResponseWriter, r *http.Request) {
	var program domain.ProgramCreate
	ReadBody(r, &program)

	p := h.service.CreateProgram(program)
	JsonResponse(w, p)
}

// ListAccounts  godoc
// @Summary      Criar novo bloco
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        id path int true "program ID"
// @Param        data body domain.TrainingBlockCreate true "input"
// @Router       /program/{id}/training-block [post]
func (h Handler) CreateTrainingBlock(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	p := h.service.GetProgramById(params["id"])
	if p == (domain.Program{}) {
		NotFoundResponse(w)
		return
	}

	var t domain.TrainingBlockCreate
	ReadBody(r, &t)

	training_block := h.service.CreateTrainingBlock(t, p)
	JsonResponse(w, training_block)
}

// ListAccounts  godoc
// @Summary      Criar nova semana
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        id path int true "program ID"
// @Param        training_block_id path int true "training week ID"
// @Param        data body domain.TrainingWeekCreate true "input"
// @Router       /program/{id}/training-block/{training_block_id}/week [post]
func (h Handler) CreateTrainingWeek(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	block := h.service.FindTrainingBlockWithProgram(params["training_block_id"], params["id"])
	if block == (domain.TrainingBlock{}) {
		NotFoundResponse(w)
		return
	}

	var week domain.TrainingWeekCreate
	ReadBody(r, &week)

	training_block := h.service.CreateTrainingWeek(week, block)
	JsonResponse(w, training_block)
}

// ListAccounts  godoc
// @Summary      Criar novo treino
// @Tags         Programa
// @Accept       json
// @Produce      json
// @Param        id path int true "program ID"
// @Param        training_block_id path int true "training week ID"
// @Param        data body domain.WorkoutCreate true "input"
// @Router       /program/{id}/training-block/{training_block_id}/week/{week_id}/workout [post]
func (h Handler) CreateWorkout(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	week := h.service.FindTrainingWeekWithProgram(
		params["week_id"],
		params["training_block_id"],
		params["id"],
	)
	if week == (domain.TrainingWeek{}) {
		NotFoundResponse(w)
		return
	}

	var workout domain.WorkoutCreate
	ReadBody(r, &week)

	training_block := h.service.CreateWorkout(workout, week)
	JsonResponse(w, training_block)
}

// ListAccounts  godoc
// @Summary      Listar exercícios
// @Tags         Exercício
// @Accept       json
// @Produce      json
// @Router       /exercise [get]
func (h Handler) ListExercises(w http.ResponseWriter, r *http.Request) {
	exercises, err := h.service.ListExercises()
	if err != nil {
		InternalErrorResponse(w)
		return
	}
	JsonResponse(w, exercises)
}

// ListAccounts  godoc
// @Summary      Criar novo exercício
// @Tags         Exercício
// @Accept       json
// @Produce      json
// @Param        data body domain.ExerciseCreate true "input"
// @Router       /exercise [post]
func (h Handler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	var e domain.ExerciseCreate
	ReadBody(r, &e)

	exercise, err := h.service.CreateExercise(e)
	if err != nil {
		InternalErrorResponse(w)
		return
	}
	JsonResponse(w, exercise)
}

// ListAccounts  godoc
// @Summary      Criar novo músculo
// @Tags         Músculo
// @Accept       json
// @Produce      json
// @Param        data body domain.MuscleCreate true "input"
// @Router       /muscle [post]
func (h Handler) CreateMuscle(w http.ResponseWriter, r *http.Request) {
	var muscle domain.MuscleCreate
	ReadBody(r, &muscle)
	m, err := h.service.CreateMuscle(muscle)
	if err != nil {
		InternalErrorResponse(w)
		return
	}

	JsonResponse(w, m)
}

// ListAccounts  godoc
// @Summary      Listar músculos
// @Tags         Músculo
// @Accept       json
// @Produce      json
// @Router       /muscle [get]
func (h Handler) ListMuscles(w http.ResponseWriter, r *http.Request) {
	muscles, err := h.service.ListMuscles()
	if err != nil {
		InternalErrorResponse(w)
		return
	}
	JsonResponse(w, muscles)
}
