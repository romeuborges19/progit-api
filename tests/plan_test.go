package tests

import (
	"net/http"
	"strings"
	"testing"

	"main/internal/domain"
)

type planFixture struct {
	program  domain.Program
	block    domain.TrainingBlock
	week     domain.TrainingWeek
	workout  domain.Workout
	exercise domain.Exercise
}

func (c apiClient) seedPlan() planFixture {
	c.t.Helper()
	var f planFixture
	c.call(http.MethodPost, "/program", domain.ProgramCreate{Name: "P1"}, http.StatusCreated, &f.program)
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B1"}, http.StatusCreated, &f.block)
	c.call(http.MethodPost, "/program/1/training-block/1/week", domain.TrainingWeekCreate{Name: "S1"}, http.StatusCreated, &f.week)
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "A", Focus: "Upper"}, http.StatusCreated, &f.workout)
	c.call(http.MethodPost, "/exercise", domain.ExerciseCreate{Name: "Supino"}, http.StatusCreated, &f.exercise)
	return f
}

func TestPlanHierarchy(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()

	if f.workout.Focus != "Upper" || f.workout.TrainingWeek.ID != f.week.ID ||
		f.workout.TrainingWeek.TrainingBlock.Program.ID != f.program.ID {
		t.Fatalf("workout = %+v", f.workout)
	}

	c.call(http.MethodPost, "/program", domain.ProgramCreate{Name: "P2"}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/program/2/training-block/1/week", domain.TrainingWeekCreate{Name: "S"}, http.StatusNotFound, nil)
	c.call(http.MethodPost, "/program/2/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "W"}, http.StatusNotFound, nil)
	c.call(http.MethodPost, "/program/1/training-block/1/week/9/workout", domain.WorkoutCreate{Name: "W"}, http.StatusNotFound, nil)
}

func TestProgramDetail(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	c.call(http.MethodPost, "/program/1/training-block/1/week/1/workout", domain.WorkoutCreate{Name: "B"}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/program/1/training-block", domain.TrainingBlockCreate{Name: "B2"}, http.StatusCreated, nil)
	for _, planned := range []domain.WorkoutExerciseCreate{
		{ExerciseID: f.exercise.ID, ExerciseOrder: 2, Sets: 3, Reps: 10},
		{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 4, Reps: 8},
	} {
		c.call(http.MethodPost, "/workout/1/exercise", planned, http.StatusCreated, nil)
	}

	var detail domain.ProgramDetail
	c.call(http.MethodGet, "/program/1", nil, http.StatusOK, &detail)
	if detail.ID != f.program.ID || detail.Name != "P1" || detail.AuthorID != 1 || len(detail.TrainingBlocks) != 2 {
		t.Fatalf("detail = %+v", detail)
	}
	first, second := detail.TrainingBlocks[0], detail.TrainingBlocks[1]
	if first.Name != "B1" || len(first.TrainingWeeks) != 1 || second.Name != "B2" || len(second.TrainingWeeks) != 0 {
		t.Fatalf("blocks = %+v", detail.TrainingBlocks)
	}
	workouts := first.TrainingWeeks[0].Workouts
	if len(workouts) != 2 || workouts[0].Focus != "Upper" || len(workouts[1].Exercises) != 0 {
		t.Fatalf("workouts = %+v", workouts)
	}
	exercises := workouts[0].Exercises
	if len(exercises) != 2 || exercises[0].ExerciseOrder != 1 || exercises[0].Sets != 4 || exercises[1].ExerciseOrder != 2 || exercises[1].Sets != 3 {
		t.Fatalf("exercises = %+v", exercises)
	}
	if got := exercises[0].Exercise; got.ID != f.exercise.ID || got.Name != "Supino" {
		t.Fatalf("exercise = %+v", got)
	}

	resp := c.call(http.MethodGet, "/program/1", nil, http.StatusOK, nil)
	if !strings.Contains(string(resp.body), `"training_weeks": []`) || !strings.Contains(string(resp.body), `"exercises": []`) {
		t.Errorf("empty children must be JSON arrays: %s", resp.body)
	}

	c.callError(http.MethodGet, "/program/999", nil, http.StatusNotFound, "not_found")
	c.callError(http.MethodGet, "/program/abc", nil, http.StatusBadRequest, "invalid_path_id")
	env.signedUp(t, "bob").callError(http.MethodGet, "/program/1", nil, http.StatusNotFound, "not_found")
}

func TestWorkoutExercises(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	rpe := 8.0
	valid := domain.WorkoutExerciseCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, Sets: 4, Reps: 8, RPE: &rpe}

	var planned domain.WorkoutExercise
	c.call(http.MethodPost, "/workout/1/exercise", valid, http.StatusCreated, &planned)
	if planned.WorkoutID != f.workout.ID || planned.Sets != 4 || planned.Reps != 8 || planned.RPE == nil || *planned.RPE != 8 || planned.Weight != nil {
		t.Fatalf("planned = %+v", planned)
	}

	tooHeavy := 10000.0
	badRPE := 11.0
	cases := []struct {
		name string
		path string
		body domain.WorkoutExerciseCreate
		want int
		code string
	}{
		{"duplicate order", "/workout/1/exercise", valid, http.StatusConflict, "already_exists"},
		{"zero sets", "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: 1, ExerciseOrder: 2, Reps: 5}, http.StatusBadRequest, "check_violation"},
		{"zero reps", "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: 1, ExerciseOrder: 2, Sets: 3}, http.StatusBadRequest, "check_violation"},
		{"rpe above 10", "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: 1, ExerciseOrder: 2, Sets: 3, Reps: 5, RPE: &badRPE}, http.StatusBadRequest, "check_violation"},
		{"weight overflow", "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: 1, ExerciseOrder: 2, Sets: 3, Reps: 5, Weight: &tooHeavy}, http.StatusBadRequest, "value_out_of_range"},
		{"unknown exercise", "/workout/1/exercise", domain.WorkoutExerciseCreate{ExerciseID: 999, ExerciseOrder: 2, Sets: 3, Reps: 5}, http.StatusBadRequest, "invalid_reference"},
		{"unknown workout", "/workout/999/exercise", valid, http.StatusNotFound, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c.callError(http.MethodPost, tc.path, tc.body, tc.want, tc.code)
		})
	}
}
