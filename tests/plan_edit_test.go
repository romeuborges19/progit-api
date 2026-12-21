package tests

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"main/internal/domain"
)

func TestUpdateWorkout(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	var squat domain.Exercise
	c.call(http.MethodPost, "/exercise", domain.ExerciseCreate{Name: "Agachamento"}, http.StatusCreated, &squat)

	var first, second, third domain.WorkoutExercise
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 4, Reps: 8}, http.StatusCreated, &first)
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: squat.ID, ExerciseOrder: 2, Sets: 3, Reps: 5}, http.StatusCreated, &second)
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 3, Sets: 3, Reps: 12}, http.StatusCreated, &third)
	c.call(http.MethodPost, "/workout/1/session", nil, http.StatusCreated, nil)
	c.call(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, WorkoutExerciseID: &third.ID, ExerciseOrder: 3, SetNumber: 1, Reps: 12, Weight: 40,
	}, http.StatusCreated, nil)

	weight := 100.0
	update := domain.WorkoutUpdate{Name: "A1", Focus: "Push", Exercises: []domain.WorkoutExerciseUpdate{
		{ID: &first.ID, WorkoutExerciseCreate: domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 2, Sets: 5, Reps: 5, Weight: &weight}},
		{ID: &second.ID, WorkoutExerciseCreate: domain.WorkoutExerciseCreate{ExerciseID: squat.ID, ExerciseOrder: 1, Sets: 3, Reps: 5}},
		{WorkoutExerciseCreate: domain.WorkoutExerciseCreate{ExerciseID: squat.ID, ExerciseOrder: 3, Sets: 2, Reps: 10}},
	}}
	var got domain.WorkoutDetail
	c.call(http.MethodPut, "/workout/1", update, http.StatusOK, &got)
	if got.Name != "A1" || got.Focus != "Push" || len(got.Exercises) != 3 {
		t.Fatalf("workout = %+v", got)
	}
	if got.Exercises[0].ID != second.ID || got.Exercises[1].ID != first.ID || got.Exercises[1].Sets != 5 ||
		got.Exercises[1].Weight == nil || *got.Exercises[1].Weight != 100 {
		t.Fatalf("exercises = %+v", got.Exercises)
	}
	if added := got.Exercises[2]; added.ID == first.ID || added.ID == second.ID || added.ID == third.ID || added.Exercise.Name != "Agachamento" {
		t.Fatalf("added exercise = %+v", added)
	}

	var link *int32
	if err := env.pool.QueryRow(context.Background(), "SELECT workout_exercise_id FROM session_sets WHERE id = 1").Scan(&link); err != nil {
		t.Fatal(err)
	}
	if link != nil {
		t.Fatalf("logged set still points to removed planned exercise %d", *link)
	}

	c.call(http.MethodPut, "/workout/1", domain.WorkoutUpdate{Name: "A2"}, http.StatusOK, &got)
	if got.Name != "A2" || len(got.Exercises) != 3 {
		t.Fatalf("omitting exercises must keep them: %+v", got)
	}

	var other domain.WorkoutExercise
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "B"}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/workout/2/exercise", domain.WorkoutExerciseCreate{ExerciseID: squat.ID, ExerciseOrder: 1, Sets: 3, Reps: 5}, http.StatusCreated, &other)

	plan := domain.WorkoutExerciseCreate{ExerciseID: squat.ID, ExerciseOrder: 1, Sets: 3, Reps: 5}
	cases := []struct {
		name string
		path string
		body domain.WorkoutUpdate
		want int
		code string
	}{
		{"exercise from another workout", "/workout/1", domain.WorkoutUpdate{Name: "X", Exercises: []domain.WorkoutExerciseUpdate{{ID: &other.ID, WorkoutExerciseCreate: plan}}}, http.StatusBadRequest, "workout_exercise_mismatch"},
		{"same id twice", "/workout/1", domain.WorkoutUpdate{Name: "X", Exercises: []domain.WorkoutExerciseUpdate{{ID: &first.ID, WorkoutExerciseCreate: plan}, {ID: &first.ID, WorkoutExerciseCreate: plan}}}, http.StatusBadRequest, "duplicate_workout_exercise"},
		{"same order twice", "/workout/1", domain.WorkoutUpdate{Name: "X", Exercises: []domain.WorkoutExerciseUpdate{{WorkoutExerciseCreate: plan}, {WorkoutExerciseCreate: plan}}}, http.StatusConflict, "already_exists"},
		{"blank name", "/workout/1", domain.WorkoutUpdate{Name: " "}, http.StatusBadRequest, "name_required"},
		{"unknown workout", "/workout/999", domain.WorkoutUpdate{Name: "X"}, http.StatusNotFound, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c.callError(http.MethodPut, tc.path, tc.body, tc.want, tc.code)
		})
	}

	var detail domain.ProgramDetail
	c.call(http.MethodGet, "/program/1", nil, http.StatusOK, &detail)
	if unchanged := detail.TrainingBlocks[0].TrainingWeeks[0].Workouts[0]; unchanged.Name != "A2" || len(unchanged.Exercises) != 3 {
		t.Fatalf("failed edits must roll back: %+v", unchanged)
	}

	c.call(http.MethodPut, "/workout/1", domain.WorkoutUpdate{Name: "A2", Exercises: []domain.WorkoutExerciseUpdate{}}, http.StatusOK, &got)
	if len(got.Exercises) != 0 {
		t.Fatalf("an empty list must remove every exercise: %+v", got)
	}
	env.signedUp(t, "bob").callError(http.MethodPut, "/workout/1", domain.WorkoutUpdate{Name: "X"}, http.StatusNotFound, "not_found")
}

func TestDeleteWorkout(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	var planned domain.WorkoutExercise
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 3, Reps: 8}, http.StatusCreated, &planned)
	c.call(http.MethodPost, "/workout/1/session", nil, http.StatusCreated, nil)
	c.call(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, WorkoutExerciseID: &planned.ID, ExerciseOrder: 1, SetNumber: 1, Reps: 8, Weight: 60,
	}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "B"}, http.StatusCreated, nil)

	env.signedUp(t, "bob").callError(http.MethodDelete, "/workout/1", nil, http.StatusNotFound, "not_found")
	c.call(http.MethodDelete, "/workout/1", nil, http.StatusNoContent, nil)
	c.callError(http.MethodDelete, "/workout/1", nil, http.StatusNotFound, "not_found")

	var detail domain.ProgramDetail
	c.call(http.MethodGet, "/program/1", nil, http.StatusOK, &detail)
	if workouts := detail.TrainingBlocks[0].TrainingWeeks[0].Workouts; len(workouts) != 1 || workouts[0].Name != "B" {
		t.Fatalf("workouts = %+v", workouts)
	}

	var session domain.Session
	c.call(http.MethodPost, "/session/1/finish", nil, http.StatusOK, &session)
	if session.WorkoutID != nil {
		t.Fatalf("session keeps a deleted workout: %+v", session)
	}
	var logged int
	if err := env.pool.QueryRow(context.Background(), "SELECT count(*) FROM session_sets WHERE workout_exercise_id IS NULL").Scan(&logged); err != nil {
		t.Fatal(err)
	}
	if logged != 1 {
		t.Fatalf("logged sets after delete = %d, want 1 kept without plan link", logged)
	}
}

func TestCopyTrainingWeek(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "B", Focus: "Lower"}, http.StatusCreated, nil)
	weight := 80.0
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 4, Reps: 8, Weight: &weight}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 2, Sets: 3, Reps: 10}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/workout/2/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 3, Reps: 5}, http.StatusCreated, nil)

	var sameBlock domain.TrainingBlockDetail
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/copy", domain.TrainingWeekCopy{Name: "S2"}, http.StatusCreated, &sameBlock)
	if sameBlock.ID != f.block.ID || len(sameBlock.TrainingWeeks) != 2 || sameBlock.TrainingWeeks[1].Name != "S2" {
		t.Fatalf("block = %+v", sameBlock)
	}
	original, copied := sameBlock.TrainingWeeks[0].Workouts, sameBlock.TrainingWeeks[1].Workouts
	if len(copied) != 2 || copied[0].Name != "A" || copied[0].Focus != "Upper" || copied[1].Name != "B" || copied[0].ID == original[0].ID {
		t.Fatalf("copied workouts = %+v", copied)
	}
	if len(copied[0].Exercises) != 2 || copied[0].Exercises[0].ID == original[0].Exercises[0].ID ||
		copied[0].Exercises[0].Sets != 4 || *copied[0].Exercises[0].Weight != 80 || len(copied[1].Exercises) != 1 {
		t.Fatalf("copied exercises = %+v", copied[0].Exercises)
	}

	heavier := 85.0
	edited := copied[0].Exercises[0]
	c.call(http.MethodPut, fmt.Sprintf("/workout/%d", copied[0].ID), domain.WorkoutUpdate{Name: "A", Exercises: []domain.WorkoutExerciseUpdate{
		{ID: &edited.ID, WorkoutExerciseCreate: domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 4, Reps: 6, Weight: &heavier}},
	}}, http.StatusOK, nil)
	var detail domain.ProgramDetail
	c.call(http.MethodGet, "/program/1", nil, http.StatusOK, &detail)
	if kept := detail.TrainingBlocks[0].TrainingWeeks[0].Workouts[0].Exercises[0]; *kept.Weight != 80 || kept.Reps != 8 {
		t.Fatalf("editing the copy changed the original: %+v", kept)
	}

	var newBlock domain.TrainingBlockDetail
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/copy", domain.TrainingWeekCopy{
		Name: "S1", NewTrainingBlock: &domain.TrainingBlockCreate{Name: "B2"},
	}, http.StatusCreated, &newBlock)
	if newBlock.Name != "B2" || len(newBlock.TrainingWeeks) != 1 || len(newBlock.TrainingWeeks[0].Workouts) != 2 {
		t.Fatalf("new block = %+v", newBlock)
	}

	var existingBlock domain.TrainingBlockDetail
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/copy", domain.TrainingWeekCopy{
		Name: "S2", TrainingBlockID: &newBlock.ID,
	}, http.StatusCreated, &existingBlock)
	if existingBlock.ID != newBlock.ID || len(existingBlock.TrainingWeeks) != 2 {
		t.Fatalf("existing block = %+v", existingBlock)
	}

	var otherProgram domain.Program
	var otherBlock domain.TrainingBlock
	c.call(http.MethodPost, "/program", domain.ProgramCreate{Name: "P2"}, http.StatusCreated, &otherProgram)
	c.call(http.MethodPost, fmt.Sprintf("/program/%d/training-block", otherProgram.ID), domain.TrainingBlockCreate{Name: "X"}, http.StatusCreated, &otherBlock)

	cases := []struct {
		name string
		path string
		body domain.TrainingWeekCopy
		want int
		code string
	}{
		{"both targets", "/program/1/training-block/1/week/1/copy", domain.TrainingWeekCopy{Name: "S", TrainingBlockID: &newBlock.ID, NewTrainingBlock: &domain.TrainingBlockCreate{Name: "B"}}, http.StatusBadRequest, "ambiguous_target"},
		{"blank name", "/program/1/training-block/1/week/1/copy", domain.TrainingWeekCopy{Name: " "}, http.StatusBadRequest, "name_required"},
		{"blank new block name", "/program/1/training-block/1/week/1/copy", domain.TrainingWeekCopy{Name: "S", NewTrainingBlock: &domain.TrainingBlockCreate{}}, http.StatusBadRequest, "name_required"},
		{"block from another program", "/program/1/training-block/1/week/1/copy", domain.TrainingWeekCopy{Name: "S", TrainingBlockID: &otherBlock.ID}, http.StatusBadRequest, "training_block_not_found"},
		{"unknown week", "/program/1/training-block/1/week/999/copy", domain.TrainingWeekCopy{Name: "S"}, http.StatusNotFound, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c.callError(http.MethodPost, tc.path, tc.body, tc.want, tc.code)
		})
	}
	env.signedUp(t, "bob").callError(http.MethodPost, "/program/1/training-block/1/week/1/copy", domain.TrainingWeekCopy{Name: "S"}, http.StatusNotFound, "not_found")
}
