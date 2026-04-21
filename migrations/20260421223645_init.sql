
-- +goose Up
CREATE TABLE IF NOT EXISTS programs (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS training_blocks (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    program_id INTEGER NOT NULL REFERENCES programs(id)
);

CREATE TABLE IF NOT EXISTS exercises (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS muscles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS training_weeks (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    training_block_id INTEGER NOT NULL REFERENCES training_blocks(id)
);

CREATE TABLE IF NOT EXISTS workouts (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    focus VARCHAR(255) NOT NULL,
    training_week_id INTEGER NOT NULL REFERENCES training_weeks(id)
);

CREATE TABLE IF NOT EXISTS workout_exercises (
    id SERIAL PRIMARY KEY,
    rpe DECIMAL,
    weight DECIMAL,
    rir DECIMAL,
    workout_id INTEGER NOT NULL REFERENCES workouts(id)
);

CREATE TABLE IF NOT EXISTS sessions (
    id SERIAL PRIMARY KEY,
    rpe DECIMAL,
    weight DECIMAL,
    rir DECIMAL,
    notes TEXT,
    session_date TIMESTAMP,
    workout_exercise_id INTEGER NOT NULL REFERENCES workout_exercises(id)
);

CREATE TABLE IF NOT EXISTS exercise_muscles (
    id SERIAL PRIMARY KEY,
    exercise_id INTEGER NOT NULL REFERENCES exercises(id),
    muscle_id INTEGER NOT NULL REFERENCES muscles(id),
    percentage DECIMAL NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS exercise_muscles;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS workout_exercises;
DROP TABLE IF EXISTS workouts;
DROP TABLE IF EXISTS training_weeks;
DROP TABLE IF EXISTS muscles;
DROP TABLE IF EXISTS exercises;
DROP TABLE IF EXISTS training_blocks;
DROP TABLE IF EXISTS programs;
