-- +goose Up
ALTER TABLE workout_exercises 
ADD exercise_id INTEGER NOT NULL REFERENCES exercises(id);

-- +goose Down
ALTER TABLE workout_exercises 
DROP exercise_id;
