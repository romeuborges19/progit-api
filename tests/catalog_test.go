package tests

import (
	"net/http"
	"strings"
	"testing"

	"main/internal/domain"
)

func TestCreateExerciseLinksMuscles(t *testing.T) {
	c := env.client(t)
	c.call(http.MethodPost, "/muscle", domain.MuscleCreate{Name: "Peito"}, http.StatusCreated, nil)
	c.call(http.MethodPost, "/muscle", domain.MuscleCreate{Name: "Tríceps"}, http.StatusCreated, nil)

	var exercise domain.Exercise
	c.call(http.MethodPost, "/exercise", domain.ExerciseCreate{Name: "Supino", MuscleIDs: []int32{2, 1, 2}}, http.StatusCreated, &exercise)
	if len(exercise.Muscles) != 2 || exercise.Muscles[0].ID != 1 || exercise.Muscles[1].ID != 2 {
		t.Fatalf("muscles = %+v, want ids [1 2]", exercise.Muscles)
	}

	var muscles []domain.Muscle
	c.call(http.MethodGet, "/muscle", nil, http.StatusOK, &muscles)
	if len(muscles) != 2 {
		t.Fatalf("muscles = %+v", muscles)
	}
}

func TestCreateExerciseRejectsNameInAnyCase(t *testing.T) {
	c := env.client(t)
	c.call(http.MethodPost, "/exercise", domain.ExerciseCreate{Name: "Supino"}, http.StatusCreated, nil)

	for _, name := range []string{"Supino", "supino", "  SUPINO  "} {
		c.callError(http.MethodPost, "/exercise", domain.ExerciseCreate{Name: name}, http.StatusConflict, "exercise_already_exists")
	}

	var exercises []domain.Exercise
	c.call(http.MethodGet, "/exercise", nil, http.StatusOK, &exercises)
	if len(exercises) != 1 || exercises[0].Name != "Supino" {
		t.Fatalf("exercises = %+v, want only Supino", exercises)
	}
}

func TestCreateExerciseWithUnknownMuscleRollsBack(t *testing.T) {
	c := env.client(t)
	c.call(http.MethodPost, "/muscle", domain.MuscleCreate{Name: "Peito"}, http.StatusCreated, nil)

	got := c.callError(http.MethodPost, "/exercise", domain.ExerciseCreate{Name: "Fantasma", MuscleIDs: []int32{1, 999}}, http.StatusBadRequest, "muscle_not_found")
	if !strings.Contains(got.Error, "999") {
		t.Errorf("error = %q, want it to name muscle 999", got.Error)
	}

	var exercises []domain.Exercise
	c.call(http.MethodGet, "/exercise", nil, http.StatusOK, &exercises)
	if len(exercises) != 0 {
		t.Fatalf("exercises = %+v, want none", exercises)
	}
}
