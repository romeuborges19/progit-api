-- +goose Up
ALTER TABLE workouts
    DROP CONSTRAINT workouts_training_week_id_fkey,
    ADD CONSTRAINT workouts_training_week_id_fkey
        FOREIGN KEY (training_week_id) REFERENCES training_weeks(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE workouts
    DROP CONSTRAINT workouts_training_week_id_fkey,
    ADD CONSTRAINT workouts_training_week_id_fkey
        FOREIGN KEY (training_week_id) REFERENCES training_weeks(id);
