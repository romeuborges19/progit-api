package handlers

import (
	"cmp"
	"log/slog"
	"net/http"

	"main/internal/app"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Options struct {
	AllowedOrigins []string
	Swagger        bool
	Logger         *slog.Logger
}

type Handler struct {
	auth    *app.AuthService
	catalog *app.CatalogService
	logbook *app.LogbookService
	plan    *app.PlanService
	options Options
	logger  *slog.Logger
}

type errorHandlerFunc func(w http.ResponseWriter, r *http.Request) error

func New(services app.Services, options Options) *Handler {
	return &Handler{
		auth:    services.Auth,
		catalog: services.Catalog,
		logbook: services.Logbook,
		plan:    services.Plan,
		options: options,
		logger:  cmp.Or(options.Logger, slog.Default()),
	}
}

func (h *Handler) Routes() http.Handler {
	r := mux.NewRouter()

	r.Handle("/auth/user", h.handle(h.register)).Methods(http.MethodPost)
	r.Handle("/auth/login", h.handle(h.login)).Methods(http.MethodPost)
	r.Handle("/auth/refresh", h.handle(h.refresh)).Methods(http.MethodPost)
	if h.options.Swagger {
		r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	}

	api := r.NewRoute().Subrouter()
	api.Use(h.authenticate)

	api.Handle("/me", h.handle(h.me)).Methods(http.MethodGet)

	api.Handle("/program", h.handle(h.listPrograms)).Methods(http.MethodGet)
	api.Handle("/program", h.handle(h.createProgram)).Methods(http.MethodPost)
	api.Handle("/program/{id}", h.handle(h.getProgram)).Methods(http.MethodGet)
	api.Handle("/program/{id}", h.handle(h.renameProgram)).Methods(http.MethodPut)
	api.Handle("/program/{id}", h.handle(h.deleteProgram)).Methods(http.MethodDelete)
	api.Handle("/program/{id}/training-block", h.handle(h.createTrainingBlock)).Methods(http.MethodPost)
	api.Handle("/program/{id}/training-block/order", h.handle(h.reorderTrainingBlocks)).Methods(http.MethodPut)
	api.Handle("/program/{id}/training-block/{training_block_id}", h.handle(h.renameTrainingBlock)).Methods(http.MethodPut)
	api.Handle("/program/{id}/training-block/{training_block_id}", h.handle(h.deleteTrainingBlock)).Methods(http.MethodDelete)
	api.Handle("/program/{id}/training-block/{training_block_id}/copy", h.handle(h.copyTrainingBlock)).Methods(http.MethodPost)
	api.Handle("/program/{id}/training-block/{training_block_id}/week", h.handle(h.createTrainingWeek)).Methods(http.MethodPost)
	api.Handle("/program/{id}/training-block/{training_block_id}/week/order", h.handle(h.reorderTrainingWeeks)).Methods(http.MethodPut)
	api.Handle("/program/{id}/training-block/{training_block_id}/week/{week_id}", h.handle(h.renameTrainingWeek)).Methods(http.MethodPut)
	api.Handle("/program/{id}/training-block/{training_block_id}/week/{week_id}", h.handle(h.deleteTrainingWeek)).Methods(http.MethodDelete)
	api.Handle("/program/{id}/training-block/{training_block_id}/week/{week_id}/workout", h.handle(h.createWorkout)).Methods(http.MethodPost)
	api.Handle("/program/{id}/training-block/{training_block_id}/week/{week_id}/workout/order", h.handle(h.reorderWorkouts)).Methods(http.MethodPut)
	api.Handle("/program/{id}/training-block/{training_block_id}/week/{week_id}/copy", h.handle(h.copyTrainingWeek)).Methods(http.MethodPost)
	api.Handle("/workout/{workout_id}", h.handle(h.updateWorkout)).Methods(http.MethodPut)
	api.Handle("/workout/{workout_id}", h.handle(h.deleteWorkout)).Methods(http.MethodDelete)
	api.Handle("/workout/{workout_id}/exercise", h.handle(h.addWorkoutExercise)).Methods(http.MethodPost)

	api.Handle("/exercise", h.handle(h.listExercises)).Methods(http.MethodGet)
	api.Handle("/exercise", h.handle(h.createExercise)).Methods(http.MethodPost)
	api.Handle("/muscle", h.handle(h.listMuscles)).Methods(http.MethodGet)
	api.Handle("/muscle", h.handle(h.createMuscle)).Methods(http.MethodPost)

	api.Handle("/workout/{workout_id}/session", h.handle(h.startSession)).Methods(http.MethodPost)
	api.Handle("/session/{session_id}/set", h.handle(h.logSessionSet)).Methods(http.MethodPost)
	api.Handle("/session/{session_id}/finish", h.handle(h.finishSession)).Methods(http.MethodPost)

	return h.logRequests(h.cors(r))
}

func (h *Handler) handle(fn errorHandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			h.writeError(w, r, err)
		}
	}
}

func (h *Handler) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		if origin, ok := h.allowedOrigin(r.Header.Get("Origin")); ok {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) allowedOrigin(origin string) (string, bool) {
	for _, allowed := range h.options.AllowedOrigins {
		if allowed == "*" || allowed == origin {
			return allowed, true
		}
	}
	return "", false
}
