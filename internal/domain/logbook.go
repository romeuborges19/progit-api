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
	WorkoutID  int32      `json:"workout_id"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	Notes      *string    `json:"notes"`
}

type SessionSetCreate struct {
	ExerciseID    int32    `json:"exercise_id"`
	WorkoutSetID  *int32   `json:"workout_set_id"`
	ExerciseOrder int32    `json:"exercise_order"`
	SetNumber     int32    `json:"set_number"`
	Reps          int32    `json:"reps"`
	Weight        float64  `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
	Notes         *string  `json:"notes"`
}

type SessionSet struct {
	ID            int32    `json:"id"`
	SessionID     int32    `json:"session_id"`
	ExerciseID    int32    `json:"exercise_id"`
	WorkoutSetID  *int32   `json:"workout_set_id"`
	ExerciseOrder int32    `json:"exercise_order"`
	SetNumber     int32    `json:"set_number"`
	Reps          int32    `json:"reps"`
	Weight        float64  `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
	Notes         *string  `json:"notes"`
}

func (s *Service) StartSession(ctx context.Context, workoutID int32, in SessionCreate) (Session, error) {
	if _, err := s.queries.GetWorkout(ctx, workoutID); err != nil {
		return Session{}, s.translate(err)
	}

	row, err := s.queries.CreateSession(ctx, db.CreateSessionParams{
		WorkoutID: workoutID,
		StartedAt: in.StartedAt,
		Notes:     in.Notes,
	})
	if err != nil {
		return Session{}, s.translate(err)
	}
	return Session(row), nil
}

func (s *Service) FinishSession(ctx context.Context, sessionID int32, in SessionFinish) (Session, error) {
	row, err := s.queries.FinishSession(ctx, db.FinishSessionParams{ID: sessionID, FinishedAt: in.FinishedAt})
	if err != nil {
		return Session{}, s.translate(err)
	}
	return Session(row), nil
}

func (s *Service) LogSessionSet(ctx context.Context, sessionID int32, in SessionSetCreate) (SessionSet, error) {
	session, err := s.queries.GetSession(ctx, sessionID)
	if err != nil {
		return SessionSet{}, s.translate(err)
	}
	if in.WorkoutSetID != nil {
		if err := s.checkPlannedSet(ctx, *in.WorkoutSetID, session.WorkoutID); err != nil {
			return SessionSet{}, err
		}
	}

	row, err := s.queries.CreateSessionSet(ctx, db.CreateSessionSetParams{
		SessionID:     session.ID,
		ExerciseID:    in.ExerciseID,
		WorkoutSetID:  in.WorkoutSetID,
		ExerciseOrder: in.ExerciseOrder,
		SetNumber:     in.SetNumber,
		Reps:          in.Reps,
		Weight:        in.Weight,
		RPE:           in.RPE,
		RIR:           in.RIR,
		Notes:         in.Notes,
	})
	if err != nil {
		return SessionSet{}, s.translate(err)
	}
	return SessionSet(row), nil
}

func (s *Service) checkPlannedSet(ctx context.Context, workoutSetID, workoutID int32) error {
	planned, err := s.queries.GetWorkoutSet(ctx, workoutSetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidInput.New("workout_set_not_found", "workout set %d not found", workoutSetID)
	}
	if err != nil {
		return s.translate(err)
	}
	if planned.WorkoutID != workoutID {
		return ErrInvalidInput.New("workout_set_mismatch", "workout set %d does not belong to workout %d", workoutSetID, workoutID)
	}
	return nil
}
