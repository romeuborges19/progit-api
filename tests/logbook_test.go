package tests

import (
	"net/http"
	"testing"
	"time"

	"main/internal/domain"
)

func TestSessionLogsExecutedSets(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "B"}, http.StatusCreated, nil)

	var plannedA, plannedB domain.WorkoutExercise
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 3, Reps: 8}, http.StatusCreated, &plannedA)
	c.call(http.MethodPost, "/workout/2/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 3, Reps: 8}, http.StatusCreated, &plannedB)

	var session domain.Session
	c.call(http.MethodPost, "/workout/1/session", nil, http.StatusCreated, &session)
	if session.WorkoutID == nil || *session.WorkoutID != f.workout.ID || session.StartedAt.IsZero() || session.FinishedAt != nil {
		t.Fatalf("session = %+v", session)
	}
	c.call(http.MethodPost, "/workout/999/session", nil, http.StatusNotFound, nil)

	var logged domain.SessionSet
	c.call(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, WorkoutExerciseID: &plannedA.ID, ExerciseOrder: 1, SetNumber: 1, Reps: 7, Weight: 100,
	}, http.StatusCreated, &logged)
	if logged.SessionID != session.ID || logged.WorkoutExerciseID == nil || *logged.WorkoutExerciseID != plannedA.ID || logged.Weight != 100 {
		t.Fatalf("logged = %+v", logged)
	}

	c.call(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, ExerciseOrder: 2, SetNumber: 1, Reps: 12, Weight: 20,
	}, http.StatusCreated, nil)

	c.callError(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, WorkoutExerciseID: &plannedB.ID, ExerciseOrder: 1, SetNumber: 2, Reps: 8, Weight: 100,
	}, http.StatusBadRequest, "workout_exercise_mismatch")

	missing := int32(999)
	c.callError(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, WorkoutExerciseID: &missing, ExerciseOrder: 1, SetNumber: 2, Reps: 8, Weight: 100,
	}, http.StatusBadRequest, "workout_exercise_not_found")
	c.callError(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, ExerciseOrder: 1, SetNumber: 1, Reps: 8, Weight: 100,
	}, http.StatusConflict, "already_exists")
	c.call(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, ExerciseOrder: 1, SetNumber: 3, Reps: 8, Weight: -1,
	}, http.StatusBadRequest, nil)
	c.call(http.MethodPost, "/session/999/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, ExerciseOrder: 1, SetNumber: 3, Reps: 8, Weight: 10,
	}, http.StatusNotFound, nil)
}

func TestFinishSession(t *testing.T) {
	c := env.client(t)
	c.seedPlan()

	started := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	c.call(http.MethodPost, "/workout/1/session", domain.SessionCreate{StartedAt: &started}, http.StatusCreated, nil)

	before := started.Add(-time.Hour)
	c.call(http.MethodPost, "/session/1/finish", domain.SessionFinish{FinishedAt: &before}, http.StatusBadRequest, nil)

	var session domain.Session
	c.call(http.MethodPost, "/session/1/finish", nil, http.StatusOK, &session)
	if session.FinishedAt == nil || !session.FinishedAt.After(started) {
		t.Fatalf("session = %+v", session)
	}
	c.call(http.MethodPost, "/session/999/finish", nil, http.StatusNotFound, nil)
}
