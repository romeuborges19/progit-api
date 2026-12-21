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
	var session Session
	err := s.inTx(ctx, func(q *db.Queries) error {
		if _, err := q.LockWorkout(ctx, db.LockWorkoutParams{ID: workoutID, AuthorID: userID}); err != nil {
			return err
		}
		row, err := q.CreateSession(ctx, db.CreateSessionParams{
			WorkoutID: &workoutID,
			UserID:    userID,
			StartedAt: in.StartedAt,
			Notes:     in.Notes,
		})
		session = Session(row)
		return err
	})
	if err != nil {
		return Session{}, s.translate(err)
	}
	return session, nil
}

func (s *Service) FinishSession(ctx context.Context, userID, sessionID int32, in SessionFinish) (Session, error) {
	row, err := s.queries.FinishSession(ctx, db.FinishSessionParams{ID: sessionID, UserID: userID, FinishedAt: in.FinishedAt})
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, s.finishedOrMissing(ctx, userID, sessionID)
	}
	if err != nil {
		return Session{}, s.translate(err)
	}
	return Session(row), nil
}

func (s *Service) LogSessionSet(ctx context.Context, userID, sessionID int32, in SessionSetCreate) (SessionSet, error) {
	var logged SessionSet
	err := s.inTx(ctx, func(q *db.Queries) error {
		session, err := q.GetSession(ctx, db.GetSessionParams{ID: sessionID, UserID: userID})
		if err != nil {
			return err
		}
		if session.FinishedAt != nil {
			return s.sessionFinished()
		}
		if in.WorkoutExerciseID != nil {
			if err := s.checkPlannedExercise(ctx, q, session.WorkoutID, in); err != nil {
				return err
			}
		}

		row, err := q.CreateSessionSet(ctx, db.CreateSessionSetParams{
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
		logged = SessionSet(row)
		return err
	})
	if err != nil {
		return SessionSet{}, s.translate(err)
	}
	return logged, nil
}

func (s *Service) checkPlannedExercise(ctx context.Context, q *db.Queries, workoutID *int32, in SessionSetCreate) error {
	if workoutID == nil {
		return s.workoutExerciseMismatch(*in.WorkoutExerciseID)
	}
	planned, err := q.GetWorkoutExerciseInWorkout(ctx, db.GetWorkoutExerciseInWorkoutParams{ID: *in.WorkoutExerciseID, WorkoutID: *workoutID})
	if errors.Is(err, pgx.ErrNoRows) {
		return s.workoutExerciseMismatch(*in.WorkoutExerciseID)
	}
	if err != nil {
		return err
	}
	if planned.ExerciseID != in.ExerciseID {
		return ErrInvalidInput.New("exercise_mismatch", "exercise %d does not match workout exercise %d", in.ExerciseID, planned.ID)
	}
	return nil
}

func (s *Service) finishedOrMissing(ctx context.Context, userID, sessionID int32) error {
	if _, err := s.queries.GetSession(ctx, db.GetSessionParams{ID: sessionID, UserID: userID}); err != nil {
		return s.translate(err)
	}
	return s.sessionFinished()
}

func (s *Service) sessionFinished() error {
	return ErrConflict.New("session_finished", "session is already finished")
}

func (s *Service) workoutExerciseMismatch(workoutExerciseID int32) error {
	return ErrInvalidInput.New("workout_exercise_mismatch", "workout exercise %d does not belong to this workout", workoutExerciseID)
}
