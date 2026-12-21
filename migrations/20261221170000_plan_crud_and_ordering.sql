-- +goose Up
ALTER TABLE training_blocks
    DROP CONSTRAINT training_blocks_program_id_fkey,
    ADD CONSTRAINT training_blocks_program_id_fkey
        FOREIGN KEY (program_id) REFERENCES programs(id) ON DELETE CASCADE,
    ADD COLUMN block_order INTEGER;

ALTER TABLE training_weeks
    DROP CONSTRAINT training_weeks_training_block_id_fkey,
    ADD CONSTRAINT training_weeks_training_block_id_fkey
        FOREIGN KEY (training_block_id) REFERENCES training_blocks(id) ON DELETE CASCADE,
    ADD COLUMN week_order INTEGER;

ALTER TABLE workouts ADD COLUMN workout_order INTEGER;

UPDATE training_blocks b SET block_order = ranked.position
FROM (SELECT id, row_number() OVER (PARTITION BY program_id ORDER BY id) AS position FROM training_blocks) ranked
WHERE b.id = ranked.id;

UPDATE training_weeks w SET week_order = ranked.position
FROM (SELECT id, row_number() OVER (PARTITION BY training_block_id ORDER BY id) AS position FROM training_weeks) ranked
WHERE w.id = ranked.id;

UPDATE workouts wo SET workout_order = ranked.position
FROM (SELECT id, row_number() OVER (PARTITION BY training_week_id ORDER BY id) AS position FROM workouts) ranked
WHERE wo.id = ranked.id;

ALTER TABLE training_blocks
    ALTER COLUMN block_order SET NOT NULL,
    ADD CONSTRAINT training_blocks_block_order_check CHECK (block_order > 0),
    ADD CONSTRAINT training_blocks_program_id_block_order_key
        UNIQUE (program_id, block_order) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE training_weeks
    ALTER COLUMN week_order SET NOT NULL,
    ADD CONSTRAINT training_weeks_week_order_check CHECK (week_order > 0),
    ADD CONSTRAINT training_weeks_training_block_id_week_order_key
        UNIQUE (training_block_id, week_order) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE workouts
    ALTER COLUMN workout_order SET NOT NULL,
    ADD CONSTRAINT workouts_workout_order_check CHECK (workout_order > 0),
    ADD CONSTRAINT workouts_training_week_id_workout_order_key
        UNIQUE (training_week_id, workout_order) DEFERRABLE INITIALLY DEFERRED;

-- +goose Down
ALTER TABLE workouts DROP COLUMN workout_order;

ALTER TABLE training_weeks
    DROP COLUMN week_order,
    DROP CONSTRAINT training_weeks_training_block_id_fkey,
    ADD CONSTRAINT training_weeks_training_block_id_fkey
        FOREIGN KEY (training_block_id) REFERENCES training_blocks(id);

ALTER TABLE training_blocks
    DROP COLUMN block_order,
    DROP CONSTRAINT training_blocks_program_id_fkey,
    ADD CONSTRAINT training_blocks_program_id_fkey
        FOREIGN KEY (program_id) REFERENCES programs(id);
