-- +goose Up
CREATE INDEX training_blocks_program_id_idx ON training_blocks (program_id);
CREATE INDEX training_weeks_training_block_id_idx ON training_weeks (training_block_id);
CREATE INDEX workouts_training_week_id_idx ON workouts (training_week_id);

-- +goose Down
DROP INDEX workouts_training_week_id_idx;
DROP INDEX training_weeks_training_block_id_idx;
DROP INDEX training_blocks_program_id_idx;
