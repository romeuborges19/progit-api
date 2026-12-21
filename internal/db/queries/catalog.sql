-- name: CreateMuscle :one
INSERT INTO muscles (name) VALUES ($1) RETURNING *;

-- name: ListMuscles :many
SELECT * FROM muscles ORDER BY id;

-- name: ListMusclesByIDs :many
SELECT * FROM muscles WHERE id = ANY(@ids::int[]) ORDER BY id;

-- name: CreateExercise :one
INSERT INTO exercises (name) VALUES ($1) RETURNING *;

-- name: ListExercises :many
SELECT * FROM exercises ORDER BY id;

-- name: LinkExerciseMuscles :exec
INSERT INTO exercise_muscles (exercise_id, muscle_id, percentage)
SELECT @exercise_id::int, unnest(@muscle_ids::int[]), 0;
