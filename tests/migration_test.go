package tests

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"main/internal/domain"

	"github.com/jackc/pgx/v5"
)

const (
	beforeExerciseNameKey = 20261221150000
	exerciseNameKey       = 20261221160000
	planOrdering          = 20261221170000
)

func TestExerciseNameKeyMergesCaseDuplicates(t *testing.T) {
	c := env.client(t)
	ctx := context.Background()
	f := c.seedPlan()

	if _, err := env.migrator.DownTo(ctx, beforeExerciseNameKey); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := env.migrator.Up(ctx); err != nil {
			t.Fatal(err)
		}
	})
	env.exec(t, `
		INSERT INTO exercises (name) VALUES (' supino '), ('SUPINO'), ('Agachamento');
		INSERT INTO muscles (name) VALUES ('Peito'), ('Tríceps');
		INSERT INTO exercise_muscles (exercise_id, muscle_id, percentage) VALUES (1, 1, 0), (2, 1, 0), (2, 2, 0), (3, 2, 0);
		INSERT INTO workout_exercises (workout_id, exercise_id, exercise_order, sets, reps) VALUES (1, 2, 1, 3, 5), (1, 3, 2, 3, 5);
		INSERT INTO sessions (user_id) VALUES (1);
		INSERT INTO session_sets (session_id, exercise_id, exercise_order, set_number, reps, weight) VALUES (1, 3, 1, 1, 5, 100);
	`)

	if _, err := env.migrator.UpTo(ctx, exerciseNameKey); err != nil {
		t.Fatal(err)
	}

	if got := env.ints(t, "SELECT id FROM exercises ORDER BY id"); !slices.Equal(got, []int32{1, 4}) {
		t.Fatalf("exercise ids = %v, want [1 4]", got)
	}
	if got := env.ints(t, "SELECT exercise_id FROM workout_exercises UNION ALL SELECT exercise_id FROM session_sets"); !slices.Equal(got, []int32{1, 1, 1}) {
		t.Fatalf("referencing exercise ids = %v, want all 1", got)
	}
	if got := env.ints(t, "SELECT muscle_id FROM exercise_muscles WHERE exercise_id = 1 ORDER BY muscle_id"); !slices.Equal(got, []int32{1, 2}) {
		t.Fatalf("merged muscles = %v, want [1 2]", got)
	}
	c.callError(http.MethodPost, "/exercise", domain.ExerciseCreate{Name: "sUpInO"}, http.StatusConflict, "exercise_already_exists")

	var exercises []domain.Exercise
	c.call(http.MethodGet, "/exercise", nil, http.StatusOK, &exercises)
	if len(exercises) != 2 || exercises[0].ID != f.exercise.ID || exercises[0].Name != "Supino" {
		t.Fatalf("exercises = %+v", exercises)
	}
}

func TestPlanOrderingBackfillsByID(t *testing.T) {
	c := env.client(t)
	ctx := context.Background()
	f := c.seedPlan()

	if _, err := env.migrator.DownTo(ctx, exerciseNameKey); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := env.migrator.Up(ctx); err != nil {
			t.Fatal(err)
		}
	})
	env.exec(t, `
		INSERT INTO programs (name, author_id) VALUES ('P2', 1);
		INSERT INTO training_blocks (name, program_id) VALUES ('X1', 2), ('B2', 1), ('X2', 2);
		INSERT INTO training_weeks (name, training_block_id) VALUES ('X1', 2), ('S2', 1), ('X2', 2);
		INSERT INTO workouts (name, focus, training_week_id) VALUES ('X1', '', 2), ('B', '', 1), ('X2', '', 2);
	`)

	if _, err := env.migrator.UpTo(ctx, planOrdering); err != nil {
		t.Fatal(err)
	}

	for _, query := range []string{
		"SELECT block_order FROM training_blocks ORDER BY id",
		"SELECT week_order FROM training_weeks ORDER BY id",
		"SELECT workout_order FROM workouts ORDER BY id",
	} {
		if got := env.ints(t, query); !slices.Equal(got, []int32{1, 1, 2, 2}) {
			t.Fatalf("%s = %v, want [1 1 2 2]", query, got)
		}
	}
	c.requireBlockOrder(f.program.ID, []string{"B1", "B2"})
	c.requireWeekOrder(f.program.ID, []string{"S1", "S2"})
	c.requireWorkoutOrder(f.program.ID, []string{"A", "B"})

	c.call(http.MethodDelete, "/program/2", nil, http.StatusNoContent, nil)
	if got := env.ints(t, "SELECT count(*)::int FROM training_blocks WHERE program_id = 2"); !slices.Equal(got, []int32{0}) {
		t.Fatalf("blocks of deleted program = %v", got)
	}
}

func (e *testEnv) exec(t *testing.T, sql string) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql); err != nil {
		t.Fatal(err)
	}
}

func (e *testEnv) ints(t *testing.T, sql string) []int32 {
	t.Helper()
	rows, err := e.pool.Query(context.Background(), sql)
	if err != nil {
		t.Fatal(err)
	}
	values, err := pgx.CollectRows(rows, pgx.RowTo[int32])
	if err != nil {
		t.Fatal(err)
	}
	return values
}
