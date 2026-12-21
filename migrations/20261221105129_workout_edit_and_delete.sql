-- +goose Up
ALTER TABLE workout_exercises
    DROP CONSTRAINT workout_exercises_workout_id_fkey,
    ADD CONSTRAINT workout_exercises_workout_id_fkey
        FOREIGN KEY (workout_id) REFERENCES workouts(id) ON DELETE CASCADE,
    DROP CONSTRAINT workout_exercises_workout_id_exercise_order_key,
    ADD CONSTRAINT workout_exercises_workout_id_exercise_order_key
        UNIQUE (workout_id, exercise_order) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE session_sets
    DROP CONSTRAINT session_sets_workout_exercise_id_fkey,
    ADD CONSTRAINT session_sets_workout_exercise_id_fkey
        FOREIGN KEY (workout_exercise_id) REFERENCES workout_exercises(id) ON DELETE SET NULL;

ALTER TABLE sessions
    ALTER COLUMN workout_id DROP NOT NULL,
    DROP CONSTRAINT sessions_workout_id_fkey,
    ADD CONSTRAINT sessions_workout_id_fkey
        FOREIGN KEY (workout_id) REFERENCES workouts(id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE sessions
    DROP CONSTRAINT sessions_workout_id_fkey,
    ADD CONSTRAINT sessions_workout_id_fkey FOREIGN KEY (workout_id) REFERENCES workouts(id),
    ALTER COLUMN workout_id SET NOT NULL;

ALTER TABLE session_sets
    DROP CONSTRAINT session_sets_workout_exercise_id_fkey,
    ADD CONSTRAINT session_sets_workout_exercise_id_fkey
        FOREIGN KEY (workout_exercise_id) REFERENCES workout_exercises(id);

ALTER TABLE workout_exercises
    DROP CONSTRAINT workout_exercises_workout_id_exercise_order_key,
    ADD CONSTRAINT workout_exercises_workout_id_exercise_order_key UNIQUE (workout_id, exercise_order),
    DROP CONSTRAINT workout_exercises_workout_id_fkey,
    ADD CONSTRAINT workout_exercises_workout_id_fkey FOREIGN KEY (workout_id) REFERENCES workouts(id);
