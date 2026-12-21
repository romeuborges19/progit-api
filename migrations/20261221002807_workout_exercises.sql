-- +goose Up
ALTER TABLE session_sets DROP COLUMN workout_set_id;
DROP TABLE workout_sets;

CREATE TABLE workout_exercises (
    id             SERIAL PRIMARY KEY,
    workout_id     INTEGER NOT NULL REFERENCES workouts(id),
    exercise_id    INTEGER NOT NULL REFERENCES exercises(id),
    exercise_order INTEGER NOT NULL CHECK (exercise_order > 0),
    sets           INTEGER NOT NULL CHECK (sets > 0),
    reps           INTEGER NOT NULL CHECK (reps > 0),
    weight         NUMERIC(6,2) CHECK (weight >= 0),
    rpe            NUMERIC(3,1) CHECK (rpe BETWEEN 0 AND 10),
    rir            NUMERIC(3,1) CHECK (rir >= 0),
    UNIQUE (workout_id, exercise_order)
);
CREATE INDEX workout_exercises_exercise_id_idx ON workout_exercises (exercise_id);

ALTER TABLE session_sets ADD COLUMN workout_exercise_id INTEGER REFERENCES workout_exercises(id);
CREATE INDEX session_sets_workout_exercise_id_idx ON session_sets (workout_exercise_id);

-- +goose Down
ALTER TABLE session_sets DROP COLUMN workout_exercise_id;
DROP TABLE workout_exercises;

CREATE TABLE workout_sets (
    id             SERIAL PRIMARY KEY,
    workout_id     INTEGER NOT NULL REFERENCES workouts(id),
    exercise_id    INTEGER NOT NULL REFERENCES exercises(id),
    exercise_order INTEGER NOT NULL CHECK (exercise_order > 0),
    set_number     INTEGER NOT NULL CHECK (set_number > 0),
    reps           INTEGER NOT NULL CHECK (reps > 0),
    weight         NUMERIC(6,2) CHECK (weight >= 0),
    rpe            NUMERIC(3,1) CHECK (rpe BETWEEN 0 AND 10),
    rir            NUMERIC(3,1) CHECK (rir >= 0),
    UNIQUE (workout_id, exercise_order, set_number)
);
CREATE INDEX workout_sets_exercise_id_idx ON workout_sets (exercise_id);

ALTER TABLE session_sets ADD COLUMN workout_set_id INTEGER REFERENCES workout_sets(id);
CREATE INDEX session_sets_workout_set_id_idx ON session_sets (workout_set_id);
