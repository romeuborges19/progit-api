package domain

import (
	"context"
	"errors"
	"time"

	"main/internal/db"

	"github.com/jackc/pgx/v5"
)

type SessionCreate struct {
	StartedAt *time.Time `json:"started_at"`
	Notes     *string    `json:"notes"`
}

type SessionFinish struct {
	FinishedAt *time.Time `json:"finished_at"`
}

type Session struct {
	ID         int32      `json:"id"`
	WorkoutID  *int32     `json:"workout_id"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	Notes      *string    `json:"notes"`
	UserID     int32      `json:"user_id"`
}

type SessionSetCreate struct {
	ExerciseID        int32    `json:"exercise_id"`
	WorkoutExerciseID *int32   `json:"workout_exercise_id"`
	ExerciseOrder     int32    `json:"exercise_order"`
	SetNumber         int32    `json:"set_number"`
	Reps              int32    `json:"reps"`
	Weight            float64  `json:"weight"`
	RPE               *float64 `json:"rpe"`
	RIR               *float64 `json:"rir"`
	Notes             *string  `json:"notes"`
}

type SessionSet struct {
	ID                int32    `json:"id"`
	SessionID         int32    `json:"session_id"`
	ExerciseID        int32    `json:"exercise_id"`
	ExerciseOrder     int32    `json:"exercise_order"`
	SetNumber         int32    `json:"set_number"`
	Reps              int32    `json:"reps"`
	Weight            float64  `json:"weight"`
	RPE               *float64 `json:"rpe"`
	RIR               *float64 `json:"rir"`
	Notes             *string  `json:"notes"`
	WorkoutExerciseID *int32   `json:"workout_exercise_id"`
}

func (s *Service) StartSession(ctx context.Context, userID, workoutID int32, in SessionCreate) (Session, error) {
	if _, err := s.queries.GetWorkout(ctx, db.GetWorkoutParams{ID: workoutID, AuthorID: userID}); err != nil {
		return Session{}, s.translate(err)
	}

	row, err := s.queries.CreateSession(ctx, db.CreateSessionParams{
		WorkoutID: &workoutID,
		UserID:    userID,
		StartedAt: in.StartedAt,
		Notes:     in.Notes,
	})
	if err != nil {
		return Session{}, s.translate(err)
	}
	return Session(row), nil
}

func (s *Service) FinishSession(ctx context.Context, userID, sessionID int32, in SessionFinish) (Session, error) {
	row, err := s.queries.FinishSession(ctx, db.FinishSessionParams{ID: sessionID, UserID: userID, FinishedAt: in.FinishedAt})
	if err != nil {
		return Session{}, s.translate(err)
	}
	return Session(row), nil
}

func (s *Service) LogSessionSet(ctx context.Context, userID, sessionID int32, in SessionSetCreate) (SessionSet, error) {
	session, err := s.queries.GetSession(ctx, db.GetSessionParams{ID: sessionID, UserID: userID})
	if err != nil {
		return SessionSet{}, s.translate(err)
	}
	if in.WorkoutExerciseID != nil {
		if err := s.checkPlannedExercise(ctx, *in.WorkoutExerciseID, session.WorkoutID); err != nil {
			return SessionSet{}, err
		}
	}

	row, err := s.queries.CreateSessionSet(ctx, db.CreateSessionSetParams{
		SessionID:         session.ID,
		ExerciseID:        in.ExerciseID,
		WorkoutExerciseID: in.WorkoutExerciseID,
		ExerciseOrder:     in.ExerciseOrder,
		SetNumber:         in.SetNumber,
		Reps:              in.Reps,
		Weight:            in.Weight,
		RPE:               in.RPE,
		RIR:               in.RIR,
		Notes:             in.Notes,
	})
	if err != nil {
		return SessionSet{}, s.translate(err)
	}
	return SessionSet(row), nil
}

func (s *Service) checkPlannedExercise(ctx context.Context, workoutExerciseID int32, workoutID *int32) error {
	planned, err := s.queries.GetWorkoutExercise(ctx, workoutExerciseID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidInput.New("workout_exercise_not_found", "workout exercise %d not found", workoutExerciseID)
	}
	if err != nil {
		return s.translate(err)
	}
	if workoutID == nil || planned.WorkoutID != *workoutID {
		return s.workoutExerciseMismatch(workoutExerciseID)
	}
	return nil
}

func (s *Service) workoutExerciseMismatch(workoutExerciseID int32) error {
	return ErrInvalidInput.New("workout_exercise_mismatch", "workout exercise %d does not belong to this workout", workoutExerciseID)
}
