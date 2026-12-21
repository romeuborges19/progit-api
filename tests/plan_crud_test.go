package tests

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"main/internal/domain"
)

func TestRenameAndDeleteProgram(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	c.logPlannedSet(f)
	var other domain.Program
	c.call(http.MethodPost, "/program", domain.ProgramCreate{Name: "P2"}, http.StatusCreated, &other)
	c.call(http.MethodPost, fmt.Sprintf("/program/%d/training-block", other.ID), domain.TrainingBlockCreate{Name: "X"}, http.StatusCreated, nil)

	var renamed domain.Program
	c.call(http.MethodPut, "/program/1", domain.NameUpdate{Name: " P1b "}, http.StatusOK, &renamed)
	if renamed.ID != f.program.ID || renamed.Name != "P1b" || renamed.AuthorID != f.program.AuthorID {
		t.Fatalf("renamed = %+v", renamed)
	}

	bob := env.signedUp(t, "bob")
	cases := []struct {
		name   string
		client apiClient
		method string
		path   string
		body   any
		want   int
		code   string
	}{
		{"blank name", c, http.MethodPut, "/program/1", domain.NameUpdate{Name: " "}, http.StatusBadRequest, "name_required"},
		{"unknown field", c, http.MethodPut, "/program/1", `{"name":"P","author_id":2}`, http.StatusBadRequest, "invalid_json"},
		{"unknown program", c, http.MethodPut, "/program/999", domain.NameUpdate{Name: "P"}, http.StatusNotFound, "not_found"},
		{"rename foreign program", bob, http.MethodPut, "/program/1", domain.NameUpdate{Name: "P"}, http.StatusNotFound, "not_found"},
		{"delete foreign program", bob, http.MethodDelete, "/program/1", nil, http.StatusNotFound, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.client.callError(tc.method, tc.path, tc.body, tc.want, tc.code)
		})
	}

	c.call(http.MethodDelete, "/program/1", nil, http.StatusNoContent, nil)
	c.callError(http.MethodDelete, "/program/1", nil, http.StatusNotFound, "not_found")
	c.callError(http.MethodGet, "/program/1", nil, http.StatusNotFound, "not_found")

	var programs []domain.ProgramSummary
	c.call(http.MethodGet, "/program", nil, http.StatusOK, &programs)
	if len(programs) != 1 || programs[0].ID != other.ID || programs[0].BlockCount != 1 {
		t.Fatalf("programs = %+v", programs)
	}
	if got := env.ints(t, "SELECT count(*)::int FROM training_weeks UNION ALL SELECT count(*)::int FROM workouts UNION ALL SELECT count(*)::int FROM workout_exercises"); !slices.Equal(got, []int32{0, 0, 0}) {
		t.Fatalf("weeks, workouts, planned exercises left = %v, want none", got)
	}
	c.requireLoggedSetDetached()
}

func TestRenameAndDeleteTrainingBlock(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	c.logPlannedSet(f)
	var kept domain.TrainingBlock
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B2"}, http.StatusCreated, &kept)
	c.call(http.MethodPost, fmt.Sprintf("/program/1/training-block/%d/week", kept.ID), domain.TrainingWeekCreate{Name: "S"}, http.StatusCreated, nil)
	var other domain.Program
	c.call(http.MethodPost, "/program", domain.ProgramCreate{Name: "P2"}, http.StatusCreated, &other)

	var renamed domain.TrainingBlock
	c.call(http.MethodPut, "/program/1/training-block/1", domain.NameUpdate{Name: "B1b"}, http.StatusOK, &renamed)
	if renamed.ID != f.block.ID || renamed.Name != "B1b" || renamed.BlockOrder != 1 || renamed.Program.ID != f.program.ID {
		t.Fatalf("renamed = %+v", renamed)
	}

	bob := env.signedUp(t, "bob")
	foreignPath := fmt.Sprintf("/program/%d/training-block/1", other.ID)
	cases := []struct {
		name   string
		client apiClient
		method string
		path   string
		body   any
		want   int
		code   string
	}{
		{"blank name", c, http.MethodPut, "/program/1/training-block/1", domain.NameUpdate{}, http.StatusBadRequest, "name_required"},
		{"unknown block", c, http.MethodPut, "/program/1/training-block/999", domain.NameUpdate{Name: "B"}, http.StatusNotFound, "not_found"},
		{"rename block of another program", c, http.MethodPut, foreignPath, domain.NameUpdate{Name: "B"}, http.StatusNotFound, "not_found"},
		{"delete block of another program", c, http.MethodDelete, foreignPath, nil, http.StatusNotFound, "not_found"},
		{"rename foreign block", bob, http.MethodPut, "/program/1/training-block/1", domain.NameUpdate{Name: "B"}, http.StatusNotFound, "not_found"},
		{"delete foreign block", bob, http.MethodDelete, "/program/1/training-block/1", nil, http.StatusNotFound, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.client.callError(tc.method, tc.path, tc.body, tc.want, tc.code)
		})
	}

	c.call(http.MethodDelete, "/program/1/training-block/1", nil, http.StatusNoContent, nil)
	c.callError(http.MethodDelete, "/program/1/training-block/1", nil, http.StatusNotFound, "not_found")

	detail := c.programDetail(f.program.ID)
	if len(detail.TrainingBlocks) != 1 || detail.TrainingBlocks[0].ID != kept.ID || len(detail.TrainingBlocks[0].TrainingWeeks) != 1 {
		t.Fatalf("blocks = %+v", detail.TrainingBlocks)
	}
	if got := env.ints(t, "SELECT count(*)::int FROM workouts UNION ALL SELECT count(*)::int FROM workout_exercises"); !slices.Equal(got, []int32{0, 0}) {
		t.Fatalf("workouts, planned exercises left = %v, want none", got)
	}
	c.requireLoggedSetDetached()
}

func TestRenameTrainingWeek(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	var otherBlock domain.TrainingBlock
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B2"}, http.StatusCreated, &otherBlock)

	var renamed domain.TrainingWeek
	c.call(http.MethodPut, "/program/1/training-block/1/week/1", domain.NameUpdate{Name: "S1b"}, http.StatusOK, &renamed)
	if renamed.ID != f.week.ID || renamed.Name != "S1b" || renamed.WeekOrder != 1 ||
		renamed.TrainingBlock.ID != f.block.ID || renamed.TrainingBlock.BlockOrder != 1 || renamed.TrainingBlock.Program.ID != f.program.ID {
		t.Fatalf("renamed = %+v", renamed)
	}
	if got := c.programDetail(f.program.ID).TrainingBlocks[0].TrainingWeeks[0].Name; got != "S1b" {
		t.Fatalf("persisted name = %q", got)
	}

	c.callError(http.MethodPut, "/program/1/training-block/1/week/1", domain.NameUpdate{Name: " "}, http.StatusBadRequest, "name_required")
	c.callError(http.MethodPut, fmt.Sprintf("/program/1/training-block/%d/week/1", otherBlock.ID), domain.NameUpdate{Name: "S"}, http.StatusNotFound, "not_found")
	c.callError(http.MethodPut, "/program/1/training-block/1/week/999", domain.NameUpdate{Name: "S"}, http.StatusNotFound, "not_found")
	env.signedUp(t, "bob").callError(http.MethodPut, "/program/1/training-block/1/week/1", domain.NameUpdate{Name: "S"}, http.StatusNotFound, "not_found")
}

func TestReorderTrainingBlocks(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	var b2, b3 domain.TrainingBlock
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B2"}, http.StatusCreated, &b2)
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B3"}, http.StatusCreated, &b3)
	if f.block.BlockOrder != 1 || b2.BlockOrder != 2 || b3.BlockOrder != 3 {
		t.Fatalf("created orders = %d, %d, %d", f.block.BlockOrder, b2.BlockOrder, b3.BlockOrder)
	}
	var other domain.Program
	var foreign domain.TrainingBlock
	c.call(http.MethodPost, "/program", domain.ProgramCreate{Name: "P2"}, http.StatusCreated, &other)
	c.call(http.MethodPost, fmt.Sprintf("/program/%d/training-block", other.ID), domain.TrainingBlockCreate{Name: "X"}, http.StatusCreated, &foreign)

	c.call(http.MethodPut, "/program/1/training-block/order", domain.OrderUpdate{IDs: []int32{b3.ID, f.block.ID, b2.ID}}, http.StatusNoContent, nil)
	c.requireBlockOrder(f.program.ID, []string{"B3", "B1", "B2"})

	path := "/program/1/training-block/order"
	c.callReorderErrors(path, []reorderCase{
		{"duplicate id", []int32{b3.ID, b3.ID, f.block.ID, b2.ID}, http.StatusBadRequest, "duplicate_id"},
		{"missing id", []int32{b3.ID, f.block.ID}, http.StatusBadRequest, "invalid_order"},
		{"unknown id", []int32{b3.ID, f.block.ID, b2.ID, 999}, http.StatusBadRequest, "invalid_order"},
		{"block of another program", []int32{b3.ID, f.block.ID, foreign.ID}, http.StatusBadRequest, "invalid_order"},
		{"empty list", []int32{}, http.StatusBadRequest, "invalid_order"},
	})
	c.callError(http.MethodPut, "/program/999/training-block/order", domain.OrderUpdate{IDs: []int32{}}, http.StatusNotFound, "not_found")
	c.callError(http.MethodPut, path, `{"ids":[1,2,3],"x":1}`, http.StatusBadRequest, "invalid_json")
	env.signedUp(t, "bob").callError(http.MethodPut, path, domain.OrderUpdate{IDs: []int32{b3.ID, f.block.ID, b2.ID}}, http.StatusNotFound, "not_found")
	c.requireBlockOrder(f.program.ID, []string{"B3", "B1", "B2"})

	var b4 domain.TrainingBlock
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B4"}, http.StatusCreated, &b4)
	if b4.BlockOrder != 4 {
		t.Fatalf("block created after reorder has order %d, want 4", b4.BlockOrder)
	}
	c.requireBlockOrder(f.program.ID, []string{"B3", "B1", "B2", "B4"})

	var empty domain.Program
	c.call(http.MethodPost, "/program", domain.ProgramCreate{Name: "Empty"}, http.StatusCreated, &empty)
	c.call(http.MethodPut, fmt.Sprintf("/program/%d/training-block/order", empty.ID), domain.OrderUpdate{IDs: []int32{}}, http.StatusNoContent, nil)
}

func TestReorderTrainingWeeks(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	var s2, s3 domain.TrainingWeek
	c.call(http.MethodPost, "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "S2"}, http.StatusCreated, &s2)
	c.call(http.MethodPost, "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "S3"}, http.StatusCreated, &s3)
	if f.week.WeekOrder != 1 || s2.WeekOrder != 2 || s3.WeekOrder != 3 {
		t.Fatalf("created orders = %d, %d, %d", f.week.WeekOrder, s2.WeekOrder, s3.WeekOrder)
	}
	var otherBlock domain.TrainingBlock
	var foreign domain.TrainingWeek
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B2"}, http.StatusCreated, &otherBlock)
	c.call(http.MethodPost, fmt.Sprintf("/program/1/training-block/%d/week", otherBlock.ID), domain.TrainingWeekCreate{Name: "X"}, http.StatusCreated, &foreign)
	if foreign.WeekOrder != 1 {
		t.Fatalf("first week of a new block has order %d", foreign.WeekOrder)
	}

	path := "/program/1/training-block/1/week/order"
	c.call(http.MethodPut, path, domain.OrderUpdate{IDs: []int32{s2.ID, s3.ID, f.week.ID}}, http.StatusNoContent, nil)
	c.requireWeekOrder(f.program.ID, []string{"S2", "S3", "S1"})

	c.callReorderErrors(path, []reorderCase{
		{"duplicate id", []int32{s2.ID, s2.ID, f.week.ID}, http.StatusBadRequest, "duplicate_id"},
		{"missing id", []int32{s2.ID, s3.ID}, http.StatusBadRequest, "invalid_order"},
		{"week of another block", []int32{s2.ID, s3.ID, f.week.ID, foreign.ID}, http.StatusBadRequest, "invalid_order"},
	})
	var otherProgram domain.Program
	c.call(http.MethodPost, "/program", domain.ProgramCreate{Name: "P2"}, http.StatusCreated, &otherProgram)
	c.callError(http.MethodPut, fmt.Sprintf("/program/%d/training-block/1/week/order", otherProgram.ID), domain.OrderUpdate{}, http.StatusNotFound, "not_found")
	c.callError(http.MethodPut, "/program/1/training-block/999/week/order", domain.OrderUpdate{}, http.StatusNotFound, "not_found")
	env.signedUp(t, "bob").callError(http.MethodPut, path, domain.OrderUpdate{IDs: []int32{s2.ID, s3.ID, f.week.ID}}, http.StatusNotFound, "not_found")
	c.requireWeekOrder(f.program.ID, []string{"S2", "S3", "S1"})

	var s4 domain.TrainingWeek
	c.call(http.MethodPost, "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "S4"}, http.StatusCreated, &s4)
	if s4.WeekOrder != 4 {
		t.Fatalf("week created after reorder has order %d, want 4", s4.WeekOrder)
	}

	var copied domain.TrainingBlockDetail
	c.call(http.MethodPost, fmt.Sprintf("/program/1/training-block/1/week/%d/copy", s2.ID), domain.TrainingWeekCopy{Name: "S5"}, http.StatusCreated, &copied)
	if names := weekNames(copied); !slices.Equal(names, []string{"S2", "S3", "S1", "S4", "S5"}) || copied.TrainingWeeks[4].WeekOrder != 5 {
		t.Fatalf("weeks after copy = %v", copied.TrainingWeeks)
	}
	c.call(http.MethodPut, fmt.Sprintf("/program/1/training-block/%d/week/order", otherBlock.ID), domain.OrderUpdate{IDs: []int32{foreign.ID}}, http.StatusNoContent, nil)
}

func TestReorderWorkouts(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	var b, cw domain.Workout
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "B"}, http.StatusCreated, &b)
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "C"}, http.StatusCreated, &cw)
	if f.workout.WorkoutOrder != 1 || b.WorkoutOrder != 2 || cw.WorkoutOrder != 3 || cw.TrainingWeek.WeekOrder != 1 {
		t.Fatalf("created workouts = %+v, %+v, %+v", f.workout, b, cw)
	}
	c.call(http.MethodPost, fmt.Sprintf("/workout/%d/exercise", cw.ID), domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 3, Reps: 5}, http.StatusCreated, nil)
	var otherWeek domain.TrainingWeek
	var foreign domain.Workout
	c.call(http.MethodPost, "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "S2"}, http.StatusCreated, &otherWeek)
	c.call(http.MethodPost, fmt.Sprintf("/program/1/training-block/1/week/%d/workout", otherWeek.ID), domain.WorkoutCreate{Name: "X"}, http.StatusCreated, &foreign)

	path := "/program/1/training-block/1/week/1/workout/order"
	c.call(http.MethodPut, path, domain.OrderUpdate{IDs: []int32{cw.ID, f.workout.ID, b.ID}}, http.StatusNoContent, nil)
	c.requireWorkoutOrder(f.program.ID, []string{"C", "A", "B"})

	c.callReorderErrors(path, []reorderCase{
		{"duplicate id", []int32{cw.ID, f.workout.ID, b.ID, b.ID}, http.StatusBadRequest, "duplicate_id"},
		{"missing id", []int32{cw.ID, f.workout.ID}, http.StatusBadRequest, "invalid_order"},
		{"workout of another week", []int32{cw.ID, f.workout.ID, foreign.ID}, http.StatusBadRequest, "invalid_order"},
	})
	c.callError(http.MethodPut, "/program/1/training-block/1/week/999/workout/order", domain.OrderUpdate{}, http.StatusNotFound, "not_found")
	env.signedUp(t, "bob").callError(http.MethodPut, path, domain.OrderUpdate{IDs: []int32{cw.ID, f.workout.ID, b.ID}}, http.StatusNotFound, "not_found")
	c.requireWorkoutOrder(f.program.ID, []string{"C", "A", "B"})

	var copied domain.TrainingBlockDetail
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/copy", domain.TrainingWeekCopy{Name: "S3"}, http.StatusCreated, &copied)
	week := copied.TrainingWeeks[len(copied.TrainingWeeks)-1]
	if names := workoutNames(week); week.Name != "S3" || !slices.Equal(names, []string{"C", "A", "B"}) {
		t.Fatalf("copied week = %+v", week)
	}
	for i, workout := range week.Workouts {
		if workout.WorkoutOrder != int32(i+1) {
			t.Fatalf("copied workout %q has order %d, want %d", workout.Name, workout.WorkoutOrder, i+1)
		}
	}
	if len(week.Workouts[0].Exercises) != 1 {
		t.Fatalf("copied workout C lost its exercises: %+v", week.Workouts[0])
	}

	var emptyWeek domain.TrainingWeek
	c.call(http.MethodPost, "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "Empty"}, http.StatusCreated, &emptyWeek)
	c.call(http.MethodPut, fmt.Sprintf("/program/1/training-block/1/week/%d/workout/order", emptyWeek.ID), domain.OrderUpdate{IDs: []int32{}}, http.StatusNoContent, nil)
}

type reorderCase struct {
	name string
	ids  []int32
	want int
	code string
}

func (c apiClient) callReorderErrors(path string, cases []reorderCase) {
	c.t.Helper()
	for _, tc := range cases {
		c.t.Run(tc.name, func(t *testing.T) {
			c.callError(http.MethodPut, path, domain.OrderUpdate{IDs: tc.ids}, tc.want, tc.code)
		})
	}
}

func (c apiClient) programDetail(programID int32) domain.ProgramDetail {
	c.t.Helper()
	var detail domain.ProgramDetail
	c.call(http.MethodGet, fmt.Sprintf("/program/%d", programID), nil, http.StatusOK, &detail)
	return detail
}

func (c apiClient) requireBlockOrder(programID int32, want []string) {
	c.t.Helper()
	blocks := c.programDetail(programID).TrainingBlocks
	names := make([]string, 0, len(blocks))
	for i, block := range blocks {
		names = append(names, block.Name)
		if block.BlockOrder != int32(i+1) {
			c.t.Fatalf("block %q has order %d, want %d", block.Name, block.BlockOrder, i+1)
		}
	}
	if !slices.Equal(names, want) {
		c.t.Fatalf("blocks = %v, want %v", names, want)
	}
}

func (c apiClient) requireWeekOrder(programID int32, want []string) {
	c.t.Helper()
	block := c.programDetail(programID).TrainingBlocks[0]
	for i, week := range block.TrainingWeeks {
		if week.WeekOrder != int32(i+1) {
			c.t.Fatalf("week %q has order %d, want %d", week.Name, week.WeekOrder, i+1)
		}
	}
	if names := weekNames(block); !slices.Equal(names, want) {
		c.t.Fatalf("weeks = %v, want %v", names, want)
	}
}

func (c apiClient) requireWorkoutOrder(programID int32, want []string) {
	c.t.Helper()
	week := c.programDetail(programID).TrainingBlocks[0].TrainingWeeks[0]
	for i, workout := range week.Workouts {
		if workout.WorkoutOrder != int32(i+1) {
			c.t.Fatalf("workout %q has order %d, want %d", workout.Name, workout.WorkoutOrder, i+1)
		}
	}
	if names := workoutNames(week); !slices.Equal(names, want) {
		c.t.Fatalf("workouts = %v, want %v", names, want)
	}
}

func weekNames(block domain.TrainingBlockDetail) []string {
	names := make([]string, 0, len(block.TrainingWeeks))
	for _, week := range block.TrainingWeeks {
		names = append(names, week.Name)
	}
	return names
}

func workoutNames(week domain.TrainingWeekDetail) []string {
	names := make([]string, 0, len(week.Workouts))
	for _, workout := range week.Workouts {
		names = append(names, workout.Name)
	}
	return names
}

func (c apiClient) logPlannedSet(f planFixture) {
	c.t.Helper()
	var planned domain.WorkoutExercise
	c.call(http.MethodPost, "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 3, Reps: 8}, http.StatusCreated, &planned)
	c.call(http.MethodPost, "/workout/1/session", nil, http.StatusCreated, nil)
	c.call(http.MethodPost, "/session/1/set", domain.SessionSetCreate{
		ExerciseID: f.exercise.ID, WorkoutExerciseID: &planned.ID, ExerciseOrder: 1, SetNumber: 1, Reps: 8, Weight: 60,
	}, http.StatusCreated, nil)
}

func (c apiClient) requireLoggedSetDetached() {
	c.t.Helper()
	var session domain.Session
	c.call(http.MethodPost, "/session/1/finish", nil, http.StatusOK, &session)
	if session.WorkoutID != nil {
		c.t.Fatalf("session keeps a deleted workout: %+v", session)
	}
	var logged int
	if err := env.pool.QueryRow(context.Background(), "SELECT count(*) FROM session_sets WHERE workout_exercise_id IS NULL").Scan(&logged); err != nil {
		c.t.Fatal(err)
	}
	if logged != 1 {
		c.t.Fatalf("logged sets after delete = %d, want 1 kept without plan link", logged)
	}
}
