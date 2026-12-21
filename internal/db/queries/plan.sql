-- name: CreateProgram :one
INSERT INTO programs (name, author_id) VALUES ($1, $2) RETURNING *;

-- name: ListPrograms :many
SELECT * FROM programs WHERE author_id = $1 ORDER BY id;

-- name: GetProgram :one
SELECT * FROM programs WHERE id = $1 AND author_id = $2;

-- name: ListProgramBlocks :many
SELECT * FROM training_blocks WHERE program_id = $1 ORDER BY id;

-- name: ListProgramWeeks :many
SELECT w.* FROM training_weeks w
JOIN training_blocks b ON b.id = w.training_block_id
WHERE b.program_id = $1
ORDER BY w.id;

-- name: ListProgramWorkouts :many
SELECT wo.* FROM workouts wo
JOIN training_weeks w ON w.id = wo.training_week_id
JOIN training_blocks b ON b.id = w.training_block_id
WHERE b.program_id = $1
ORDER BY wo.id;

-- name: ListProgramWorkoutExercises :many
SELECT we.id, we.workout_id, we.exercise_order, we.sets, we.reps, we.weight, we.rpe, we.rir,
       e.id AS exercise_id, e.name AS exercise_name
FROM workout_exercises we
JOIN exercises e ON e.id = we.exercise_id
JOIN workouts wo ON wo.id = we.workout_id
JOIN training_weeks w ON w.id = wo.training_week_id
JOIN training_blocks b ON b.id = w.training_block_id
WHERE b.program_id = $1
ORDER BY we.workout_id, we.exercise_order;

-- name: CreateTrainingBlock :one
INSERT INTO training_blocks (name, program_id) VALUES ($1, $2) RETURNING *;

-- name: GetTrainingBlockInProgram :one
SELECT b.id, b.name, p.id AS program_id, p.name AS program_name, p.author_id AS program_author_id
FROM training_blocks b
JOIN programs p ON p.id = b.program_id
WHERE b.id = @block_id AND p.id = @program_id AND p.author_id = @author_id;

-- name: CreateTrainingWeek :one
INSERT INTO training_weeks (name, training_block_id) VALUES ($1, $2) RETURNING *;

-- name: GetTrainingWeekInBlock :one
SELECT w.id, w.name,
       b.id AS block_id, b.name AS block_name,
       p.id AS program_id, p.name AS program_name, p.author_id AS program_author_id
FROM training_weeks w
JOIN training_blocks b ON b.id = w.training_block_id
JOIN programs p ON p.id = b.program_id
WHERE w.id = @week_id AND b.id = @block_id AND p.id = @program_id AND p.author_id = @author_id;

-- name: CreateWorkout :one
INSERT INTO workouts (name, focus, training_week_id) VALUES ($1, $2, $3) RETURNING *;

-- name: GetWorkout :one
SELECT w.* FROM workouts w
JOIN training_weeks tw ON tw.id = w.training_week_id
JOIN training_blocks b ON b.id = tw.training_block_id
JOIN programs p ON p.id = b.program_id
WHERE w.id = @id AND p.author_id = @author_id;

-- name: CreateWorkoutExercise :one
INSERT INTO workout_exercises (workout_id, exercise_id, exercise_order, sets, reps, weight, rpe, rir)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetWorkoutExercise :one
SELECT * FROM workout_exercises WHERE id = $1;

-- name: ListWeekWorkouts :many
SELECT * FROM workouts WHERE training_week_id = $1 ORDER BY id;

-- name: UpdateWorkout :one
UPDATE workouts SET name = @name, focus = @focus WHERE id = @id RETURNING *;

-- name: DeleteWorkout :execrows
DELETE FROM workouts w
USING training_weeks tw, training_blocks b, programs p
WHERE w.id = @id
  AND tw.id = w.training_week_id
  AND b.id = tw.training_block_id
  AND p.id = b.program_id
  AND p.author_id = @author_id;

-- name: ListWorkoutExerciseIDs :many
SELECT id FROM workout_exercises WHERE workout_id = $1;

-- name: DeleteWorkoutExercisesExcept :exec
DELETE FROM workout_exercises
WHERE workout_id = @workout_id AND NOT (id = ANY(@keep_ids::int[]));

-- name: UpdateWorkoutExercise :exec
UPDATE workout_exercises
SET exercise_id = @exercise_id, exercise_order = @exercise_order, sets = @sets, reps = @reps,
    weight = @weight, rpe = @rpe, rir = @rir
WHERE id = @id AND workout_id = @workout_id;

-- name: ListWorkoutExerciseDetails :many
SELECT we.id, we.workout_id, we.exercise_order, we.sets, we.reps, we.weight, we.rpe, we.rir,
       e.id AS exercise_id, e.name AS exercise_name
FROM workout_exercises we
JOIN exercises e ON e.id = we.exercise_id
WHERE we.workout_id = $1
ORDER BY we.exercise_order;

-- name: CopyWorkoutExercises :exec
INSERT INTO workout_exercises (workout_id, exercise_id, exercise_order, sets, reps, weight, rpe, rir)
SELECT @target_workout_id::int, exercise_id, exercise_order, sets, reps, weight, rpe, rir
FROM workout_exercises
WHERE workout_id = @source_workout_id::int;
