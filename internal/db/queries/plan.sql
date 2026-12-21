-- name: CreateProgram :one
INSERT INTO programs (name) VALUES ($1) RETURNING *;

-- name: ListPrograms :many
SELECT * FROM programs ORDER BY id;

-- name: GetProgram :one
SELECT * FROM programs WHERE id = $1;

-- name: CreateTrainingBlock :one
INSERT INTO training_blocks (name, program_id) VALUES ($1, $2) RETURNING *;

-- name: GetTrainingBlockInProgram :one
SELECT b.id, b.name, p.id AS program_id, p.name AS program_name
FROM training_blocks b
JOIN programs p ON p.id = b.program_id
WHERE b.id = @block_id AND p.id = @program_id;

-- name: CreateTrainingWeek :one
INSERT INTO training_weeks (name, training_block_id) VALUES ($1, $2) RETURNING *;

-- name: GetTrainingWeekInBlock :one
SELECT w.id, w.name,
       b.id AS block_id, b.name AS block_name,
       p.id AS program_id, p.name AS program_name
FROM training_weeks w
JOIN training_blocks b ON b.id = w.training_block_id
JOIN programs p ON p.id = b.program_id
WHERE w.id = @week_id AND b.id = @block_id AND p.id = @program_id;

-- name: CreateWorkout :one
INSERT INTO workouts (name, focus, training_week_id) VALUES ($1, $2, $3) RETURNING *;

-- name: GetWorkout :one
SELECT * FROM workouts WHERE id = $1;

-- name: CreateWorkoutSet :one
INSERT INTO workout_sets (workout_id, exercise_id, exercise_order, set_number, reps, weight, rpe, rir)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetWorkoutSet :one
SELECT * FROM workout_sets WHERE id = $1;
