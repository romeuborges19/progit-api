package tests

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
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
		{"same order twice", "/workout/1", domain.WorkoutUpdate{Name: "X", Exercises: []domain.WorkoutExerciseUpdate{{WorkoutExerciseCreate: plan}, {WorkoutExerciseCreate: plan}}}, http.StatusBadRequest, "duplicate_exercise_order"},
		{"name too long", "/workout/1", domain.WorkoutUpdate{Name: strings.Repeat("x", 256)}, http.StatusBadRequest, "value_too_long"},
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

func TestUpdateWorkoutSwappingExerciseReplacesThePlannedRow(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	var squat domain.Exercise
	c.call(http.MethodPost, "/exercise", domain.ExerciseCreate{Name: "Agachamento"}, http.StatusCreated, &squat)

	var planned domain.WorkoutExercise
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 3, Reps: 8}, http.StatusCreated, &planned)
	c.call(http.MethodPost, "/workout/1/session", nil, http.StatusCreated, nil)
	c.call(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, WorkoutExerciseID: &planned.ID, ExerciseOrder: 1, SetNumber: 1, Reps: 8, Weight: 60,
	}, http.StatusCreated, nil)

	var got domain.WorkoutDetail
	c.call(http.MethodPut, "/workout/1", domain.WorkoutUpdate{Name: "A", Exercises: []domain.WorkoutExerciseUpdate{
		{ID: &planned.ID, WorkoutExerciseCreate: domain.WorkoutExerciseCreate{ExerciseID: squat.ID, ExerciseOrder: 1, Sets: 5, Reps: 5}},
	}}, http.StatusOK, &got)
	if len(got.Exercises) != 1 || got.Exercises[0].ID == planned.ID || got.Exercises[0].Exercise.ID != squat.ID {
		t.Fatalf("exercises = %+v", got.Exercises)
	}

	var link *int32
	if err := env.pool.QueryRow(context.Background(), "SELECT workout_exercise_id FROM session_sets WHERE id = 1").Scan(&link); err != nil {
		t.Fatal(err)
	}
	if link != nil {
		t.Fatalf("logged %s set now points to planned %s row %d", f.exercise.Name, squat.Name, *link)
	}
}

func TestDeleteWorkout(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	c.logPlannedSet(f)
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "B"}, http.StatusCreated, nil)

	env.signedUp(t, "bob").callError(http.MethodDelete, "/workout/1", nil, http.StatusNotFound, "not_found")
	c.call(http.MethodDelete, "/workout/1", nil, http.StatusNoContent, nil)
	c.callError(http.MethodDelete, "/workout/1", nil, http.StatusNotFound, "not_found")

	var detail domain.ProgramDetail
	c.call(http.MethodGet, "/program/1", nil, http.StatusOK, &detail)
	if workouts := detail.TrainingBlocks[0].TrainingWeeks[0].Workouts; len(workouts) != 1 || workouts[0].Name != "B" {
		t.Fatalf("workouts = %+v", workouts)
	}
	c.requireLoggedSetDetached()
}

func TestDeleteTrainingWeek(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	c.logPlannedSet(f)
	var kept domain.TrainingWeek
	c.call(http.MethodPost, "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "S2"}, http.StatusCreated, &kept)
	var otherBlock domain.TrainingBlock
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B2"}, http.StatusCreated, &otherBlock)

	env.signedUp(t, "bob").callError(http.MethodDelete, "/program/1/training-block/1/week/1", nil, http.StatusNotFound, "not_found")
	c.callError(http.MethodDelete, fmt.Sprintf("/program/1/training-block/%d/week/1", otherBlock.ID), nil, http.StatusNotFound, "not_found")
	c.call(http.MethodDelete, "/program/1/training-block/1/week/1", nil, http.StatusNoContent, nil)
	c.callError(http.MethodDelete, "/program/1/training-block/1/week/1", nil, http.StatusNotFound, "not_found")

	var detail domain.ProgramDetail
	c.call(http.MethodGet, "/program/1", nil, http.StatusOK, &detail)
	if weeks := detail.TrainingBlocks[0].TrainingWeeks; len(weeks) != 1 || weeks[0].ID != kept.ID {
		t.Fatalf("weeks = %+v", weeks)
	}
	c.requireLoggedSetDetached()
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

func TestCopyTrainingBlock(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	weight := 80.0
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "B", Focus: "Lower"}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 4, Reps: 8, Weight: &weight}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 2, Sets: 3, Reps: 10}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/workout/2/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 3, Reps: 5}, http.StatusCreated, nil)
	var s2, s3 domain.TrainingWeek
	c.call(http.MethodPost, "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "S2"}, http.StatusCreated, &s2)
	c.call(http.MethodPost, "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "S3"}, http.StatusCreated, &s3)
	var deload domain.Workout
	c.call(http.MethodPost, fmt.Sprintf("/program/1/training-block/1/week/%d/workout", s2.ID), domain.WorkoutCreate{Name: "C"}, http.StatusCreated, &deload)
	c.call(http.MethodPost, fmt.Sprintf("/workout/%d/exercise", deload.ID), domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 2, Reps: 6}, http.StatusCreated, nil)
	c.call(http.MethodPut, "/program/1/training-block/1/week/order", domain.OrderUpdate{IDs: []int32{s2.ID, f.week.ID, s3.ID}}, http.StatusNoContent, nil)
	c.call(http.MethodPut, "/program/1/training-block/1/week/1/workout/order", domain.OrderUpdate{IDs: []int32{2, 1}}, http.StatusNoContent, nil)
	var b2 domain.TrainingBlock
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B2"}, http.StatusCreated, &b2)

	source := c.programDetail(f.program.ID).TrainingBlocks[0]
	var copied domain.TrainingBlockDetail
	c.call(http.MethodPost, "/program/1/training-block/1/copy", domain.TrainingBlockCopy{Name: " B1 copy "}, http.StatusCreated, &copied)
	if copied.ID == f.block.ID || copied.ID == b2.ID || copied.Name != "B1 copy" || copied.BlockOrder != 3 {
		t.Fatalf("copied block = %+v", copied)
	}
	wantShape := blockShape(source)
	if got := blockShape(copied); !slices.Equal(got, wantShape) {
		t.Fatalf("copied block = %v, want %v", got, wantShape)
	}
	if names := weekNames(copied); !slices.Equal(names, []string{"S2", "S1", "S3"}) {
		t.Fatalf("copied weeks = %v", names)
	}
	if names := workoutNames(copied.TrainingWeeks[1]); !slices.Equal(names, []string{"B", "A"}) {
		t.Fatalf("copied workouts = %v", names)
	}
	sourceIDs := planIDs(source)
	for _, id := range planIDs(copied) {
		if slices.Contains(sourceIDs, id) {
			t.Fatalf("copy shares %s with the source", id)
		}
	}
	if blocks := c.programDetail(f.program.ID).TrainingBlocks; len(blocks) != 3 || blocks[2].ID != copied.ID {
		t.Fatalf("blocks after copy = %+v", blocks)
	}

	sourceWorkout := source.TrainingWeeks[1].Workouts[1]
	c.call(http.MethodPut, fmt.Sprintf("/workout/%d", sourceWorkout.ID), domain.WorkoutUpdate{Name: "A2", Exercises: []domain.WorkoutExerciseUpdate{
		{ID: &sourceWorkout.Exercises[0].ID, WorkoutExerciseCreate: domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 5, Reps: 3}},
	}}, http.StatusOK, nil)
	c.call(http.MethodDelete, fmt.Sprintf("/program/1/training-block/1/week/%d", s2.ID), nil, http.StatusNoContent, nil)
	c.call(http.MethodDelete, "/program/1/training-block/1", nil, http.StatusNoContent, nil)
	blocks := c.programDetail(f.program.ID).TrainingBlocks
	if len(blocks) != 2 || blocks[1].ID != copied.ID {
		t.Fatalf("blocks after deleting the source = %+v", blocks)
	}
	if got := blockShape(blocks[1]); !slices.Equal(got, wantShape) {
		t.Fatalf("copy after editing and deleting the source = %v, want %v", got, wantShape)
	}

	var empty domain.TrainingBlockDetail
	c.call(http.MethodPost, fmt.Sprintf("/program/1/training-block/%d/copy", b2.ID), domain.TrainingBlockCopy{Name: "B2 copy"}, http.StatusCreated, &empty)
	if empty.ID == b2.ID || empty.Name != "B2 copy" || empty.BlockOrder != 4 || empty.TrainingWeeks == nil || len(empty.TrainingWeeks) != 0 {
		t.Fatalf("copied empty block = %+v", empty)
	}

	var otherProgram domain.Program
	var otherBlock domain.TrainingBlock
	c.call(http.MethodPost, "/program", domain.ProgramCreate{Name: "P2"}, http.StatusCreated, &otherProgram)
	c.call(http.MethodPost, fmt.Sprintf("/program/%d/training-block", otherProgram.ID), domain.TrainingBlockCreate{Name: "X"}, http.StatusCreated, &otherBlock)
	path := fmt.Sprintf("/program/1/training-block/%d/copy", b2.ID)
	bob := env.signedUp(t, "bob")
	cases := []struct {
		name   string
		client apiClient
		path   string
		body   any
		want   int
		code   string
	}{
		{"blank name", c, path, domain.TrainingBlockCopy{Name: " "}, http.StatusBadRequest, "name_required"},
		{"unknown field", c, path, `{"name":"B","training_weeks":[]}`, http.StatusBadRequest, "invalid_json"},
		{"unknown block", c, "/program/1/training-block/999/copy", domain.TrainingBlockCopy{Name: "B"}, http.StatusNotFound, "not_found"},
		{"block of another program", c, fmt.Sprintf("/program/1/training-block/%d/copy", otherBlock.ID), domain.TrainingBlockCopy{Name: "B"}, http.StatusNotFound, "not_found"},
		{"unknown program", c, fmt.Sprintf("/program/999/training-block/%d/copy", b2.ID), domain.TrainingBlockCopy{Name: "B"}, http.StatusNotFound, "not_found"},
		{"foreign program", bob, path, domain.TrainingBlockCopy{Name: "B"}, http.StatusNotFound, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.client.callError(http.MethodPost, tc.path, tc.body, tc.want, tc.code)
		})
	}
	if got := env.ints(t, "SELECT count(*)::int FROM training_blocks"); !slices.Equal(got, []int32{4}) {
		t.Fatalf("training blocks after rejected copies = %v, want 4", got)
	}
}

func blockShape(block domain.TrainingBlockDetail) []string {
	var shape []string
	for _, week := range block.TrainingWeeks {
		shape = append(shape, fmt.Sprintf("week %d %s", week.WeekOrder, week.Name))
		for _, workout := range week.Workouts {
			shape = append(shape, fmt.Sprintf("  workout %d %s %s", workout.WorkoutOrder, workout.Name, workout.Focus))
			for _, ex := range workout.Exercises {
				weight := "-"
				if ex.Weight != nil {
					weight = fmt.Sprint(*ex.Weight)
				}
				shape = append(shape, fmt.Sprintf("    exercise %d %s %dx%d %s", ex.ExerciseOrder, ex.Exercise.Name, ex.Sets, ex.Reps, weight))
			}
		}
	}
	return shape
}

func planIDs(block domain.TrainingBlockDetail) []string {
	var ids []string
	for _, week := range block.TrainingWeeks {
		ids = append(ids, fmt.Sprintf("week %d", week.ID))
		for _, workout := range week.Workouts {
			ids = append(ids, fmt.Sprintf("workout %d", workout.ID))
			for _, ex := range workout.Exercises {
				ids = append(ids, fmt.Sprintf("workout exercise %d", ex.ID))
			}
		}
	}
	return ids
}
