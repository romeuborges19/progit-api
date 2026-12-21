package tests

import (
	"net/http"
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

func TestWorkoutSets(t *testing.T) {
	c := env.client(t)
	f := c.seedPlan()
	rpe := 8.0
	valid := domain.WorkoutSetCreate{ExerciseID: f.exercise.ID, ExerciseOrder: 1, SetNumber: 1, Reps: 8, RPE: &rpe}

	var set domain.WorkoutSet
	c.call(http.MethodPost, "/workout/1/set", valid, http.StatusCreated, &set)
	if set.WorkoutID != f.workout.ID || set.Reps != 8 || set.RPE == nil || *set.RPE != 8 || set.Weight != nil {
		t.Fatalf("set = %+v", set)
	}

	tooHeavy := 10000.0
	badRPE := 11.0
	cases := []struct {
		name string
		path string
		body domain.WorkoutSetCreate
		want int
		code string
	}{
		{"duplicate set", "/workout/1/set", valid, http.StatusConflict, "already_exists"},
		{"zero reps", "/workout/1/set", domain.WorkoutSetCreate{ExerciseID: 1, ExerciseOrder: 1, SetNumber: 2}, http.StatusBadRequest, "check_violation"},
		{"rpe above 10", "/workout/1/set", domain.WorkoutSetCreate{ExerciseID: 1, ExerciseOrder: 1, SetNumber: 2, Reps: 5, RPE: &badRPE}, http.StatusBadRequest, "check_violation"},
		{"weight overflow", "/workout/1/set", domain.WorkoutSetCreate{ExerciseID: 1, ExerciseOrder: 1, SetNumber: 2, Reps: 5, Weight: &tooHeavy}, http.StatusBadRequest, "value_out_of_range"},
		{"unknown exercise", "/workout/1/set", domain.WorkoutSetCreate{ExerciseID: 999, ExerciseOrder: 1, SetNumber: 2, Reps: 5}, http.StatusBadRequest, "invalid_reference"},
		{"unknown workout", "/workout/999/set", valid, http.StatusNotFound, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c.callError(http.MethodPost, tc.path, tc.body, tc.want, tc.code)
		})
	}
}
