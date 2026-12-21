-- +goose Up
DROP TABLE sessions;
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

CREATE TABLE sessions (
    id          SERIAL PRIMARY KEY,
    workout_id  INTEGER NOT NULL REFERENCES workouts(id),
    started_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at TIMESTAMPTZ,
    notes       TEXT,
    CHECK (finished_at IS NULL OR finished_at >= started_at)
);
CREATE INDEX sessions_workout_id_idx ON sessions (workout_id);

CREATE TABLE session_sets (
    id             SERIAL PRIMARY KEY,
    session_id     INTEGER NOT NULL REFERENCES sessions(id),
    exercise_id    INTEGER NOT NULL REFERENCES exercises(id),
    workout_set_id INTEGER REFERENCES workout_sets(id),
    exercise_order INTEGER NOT NULL CHECK (exercise_order > 0),
    set_number     INTEGER NOT NULL CHECK (set_number > 0),
    reps           INTEGER NOT NULL CHECK (reps >= 0),
    weight         NUMERIC(6,2) NOT NULL CHECK (weight >= 0),
    rpe            NUMERIC(3,1) CHECK (rpe BETWEEN 0 AND 10),
    rir            NUMERIC(3,1) CHECK (rir >= 0),
    notes          TEXT,
    UNIQUE (session_id, exercise_order, set_number)
);
CREATE INDEX session_sets_exercise_id_idx ON session_sets (exercise_id);
CREATE INDEX session_sets_workout_set_id_idx ON session_sets (workout_set_id);

-- +goose Down
DROP TABLE session_sets;
DROP TABLE sessions;
DROP TABLE workout_sets;

CREATE TABLE workout_exercises (
    id          SERIAL PRIMARY KEY,
    rpe         DECIMAL,
    weight      DECIMAL,
    rir         DECIMAL,
    workout_id  INTEGER NOT NULL REFERENCES workouts(id),
    exercise_id INTEGER NOT NULL REFERENCES exercises(id)
);

CREATE TABLE sessions (
    id                  SERIAL PRIMARY KEY,
    rpe                 DECIMAL,
    weight              DECIMAL,
    rir                 DECIMAL,
    notes               TEXT,
    session_date        TIMESTAMP,
    workout_exercise_id INTEGER NOT NULL REFERENCES workout_exercises(id)
);
