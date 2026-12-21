-- name: CreateProgram :one
INSERT INTO programs (name, author_id) VALUES ($1, $2) RETURNING *;

-- name: ListPrograms :many
SELECT sqlc.embed(p),
       count(DISTINCT b.id)::int AS block_count,
       count(DISTINCT w.id)::int AS week_count,
       count(wo.id)::int AS workout_count
FROM programs p
LEFT JOIN training_blocks b ON b.program_id = p.id
LEFT JOIN training_weeks w ON w.training_block_id = b.id
LEFT JOIN workouts wo ON wo.training_week_id = w.id
WHERE p.author_id = $1
GROUP BY p.id
ORDER BY p.id;

-- name: GetProgram :one
SELECT * FROM programs WHERE id = $1 AND author_id = $2;

-- name: LockProgram :one
SELECT * FROM programs WHERE id = $1 AND author_id = $2 FOR NO KEY UPDATE;

-- name: UpdateProgramName :one
UPDATE programs SET name = @name WHERE id = @id AND author_id = @author_id RETURNING *;

-- name: DeleteProgram :execrows
DELETE FROM programs WHERE id = @id AND author_id = @author_id;

-- name: ListProgramBlocks :many
SELECT b.* FROM training_blocks b
WHERE b.program_id = @program_id AND (sqlc.narg('block_id')::int IS NULL OR b.id = sqlc.narg('block_id')::int)
ORDER BY b.block_order, b.id;

-- name: ListProgramWeeks :many
SELECT w.* FROM training_weeks w
JOIN training_blocks b ON b.id = w.training_block_id
WHERE b.program_id = @program_id AND (sqlc.narg('block_id')::int IS NULL OR b.id = sqlc.narg('block_id')::int)
ORDER BY w.week_order, w.id;

-- name: ListProgramWorkouts :many
SELECT wo.* FROM workouts wo
JOIN training_weeks w ON w.id = wo.training_week_id
JOIN training_blocks b ON b.id = w.training_block_id
WHERE b.program_id = @program_id AND (sqlc.narg('block_id')::int IS NULL OR b.id = sqlc.narg('block_id')::int)
ORDER BY wo.workout_order, wo.id;

-- name: ListProgramWorkoutExercises :many
SELECT sqlc.embed(we), e.name AS exercise_name
FROM workout_exercises we
JOIN exercises e ON e.id = we.exercise_id
JOIN workouts wo ON wo.id = we.workout_id
JOIN training_weeks w ON w.id = wo.training_week_id
JOIN training_blocks b ON b.id = w.training_block_id
WHERE b.program_id = @program_id AND (sqlc.narg('block_id')::int IS NULL OR b.id = sqlc.narg('block_id')::int)
ORDER BY we.workout_id, we.exercise_order;

-- name: CreateTrainingBlock :one
INSERT INTO training_blocks (name, program_id, block_order)
VALUES ($1, $2, (SELECT COALESCE(MAX(block_order), 0) + 1 FROM training_blocks WHERE program_id = $2))
RETURNING *;

-- name: LockTrainingBlockInProgram :one
SELECT b.id, b.name, b.block_order, p.id AS program_id, p.name AS program_name, p.author_id AS program_author_id
FROM training_blocks b
JOIN programs p ON p.id = b.program_id
WHERE b.id = @block_id AND p.id = @program_id AND p.author_id = @author_id
FOR NO KEY UPDATE OF b;

-- name: UpdateTrainingBlockName :one
UPDATE training_blocks SET name = @name WHERE id = @id RETURNING *;

-- name: DeleteTrainingBlock :execrows
DELETE FROM training_blocks b
USING programs p
WHERE b.id = @block_id
  AND p.id = b.program_id
  AND p.id = @program_id
  AND p.author_id = @author_id;

-- name: ListTrainingBlockIDs :many
SELECT id FROM training_blocks WHERE program_id = $1;

-- name: ReorderTrainingBlocks :exec
UPDATE training_blocks b SET block_order = o.position
FROM unnest(@ids::int[]) WITH ORDINALITY AS o(id, position)
WHERE b.id = o.id AND b.program_id = @program_id;

-- name: CreateTrainingWeek :one
INSERT INTO training_weeks (name, training_block_id, week_order)
VALUES ($1, $2, (SELECT COALESCE(MAX(week_order), 0) + 1 FROM training_weeks WHERE training_block_id = $2))
RETURNING *;

-- name: GetTrainingWeekInBlock :one
SELECT w.id, w.name,
       b.id AS block_id, b.name AS block_name,
       p.id AS program_id, p.name AS program_name, p.author_id AS program_author_id
FROM training_weeks w
JOIN training_blocks b ON b.id = w.training_block_id
JOIN programs p ON p.id = b.program_id
WHERE w.id = @week_id AND b.id = @block_id AND p.id = @program_id AND p.author_id = @author_id;

-- name: LockTrainingWeekInBlock :one
SELECT w.id, w.name, w.week_order,
       b.id AS block_id, b.name AS block_name, b.block_order,
       p.id AS program_id, p.name AS program_name, p.author_id AS program_author_id
FROM training_weeks w
JOIN training_blocks b ON b.id = w.training_block_id
JOIN programs p ON p.id = b.program_id
WHERE w.id = @week_id AND b.id = @block_id AND p.id = @program_id AND p.author_id = @author_id
FOR NO KEY UPDATE OF w;

-- name: UpdateTrainingWeekName :one
UPDATE training_weeks SET name = @name WHERE id = @id RETURNING *;

-- name: ListTrainingWeekIDs :many
SELECT id FROM training_weeks WHERE training_block_id = $1;

-- name: ReorderTrainingWeeks :exec
UPDATE training_weeks w SET week_order = o.position
FROM unnest(@ids::int[]) WITH ORDINALITY AS o(id, position)
WHERE w.id = o.id AND w.training_block_id = @training_block_id;

-- name: DeleteTrainingWeek :execrows
DELETE FROM training_weeks w
USING training_blocks b, programs p
WHERE w.id = @week_id
  AND b.id = w.training_block_id
  AND b.id = @block_id
  AND p.id = b.program_id
  AND p.id = @program_id
  AND p.author_id = @author_id;

-- name: CreateWorkout :one
INSERT INTO workouts (name, focus, training_week_id, workout_order)
VALUES ($1, $2, $3, (SELECT COALESCE(MAX(workout_order), 0) + 1 FROM workouts WHERE training_week_id = $3))
RETURNING *;

-- name: ListWorkoutIDs :many
SELECT id FROM workouts WHERE training_week_id = $1;

-- name: ReorderWorkouts :exec
UPDATE workouts wo SET workout_order = o.position
FROM unnest(@ids::int[]) WITH ORDINALITY AS o(id, position)
WHERE wo.id = o.id AND wo.training_week_id = @training_week_id;

-- name: LockWorkout :one
SELECT w.* FROM workouts w
JOIN training_weeks tw ON tw.id = w.training_week_id
JOIN training_blocks b ON b.id = tw.training_block_id
JOIN programs p ON p.id = b.program_id
WHERE w.id = @id AND p.author_id = @author_id
FOR NO KEY UPDATE OF w;

-- name: CreateWorkoutExercise :one
INSERT INTO workout_exercises (workout_id, exercise_id, exercise_order, sets, reps, weight, rpe, rir)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetWorkoutExerciseInWorkout :one
SELECT * FROM workout_exercises WHERE id = @id AND workout_id = @workout_id FOR SHARE;

-- name: ListWeekWorkouts :many
SELECT * FROM workouts WHERE training_week_id = $1 ORDER BY workout_order, id;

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

-- name: ListWorkoutExercises :many
SELECT * FROM workout_exercises WHERE workout_id = $1 ORDER BY exercise_order;

-- name: DeleteWorkoutExercisesExcept :exec
DELETE FROM workout_exercises
WHERE workout_id = @workout_id AND NOT (id = ANY(COALESCE(@keep_ids::int[], '{}')));

-- name: UpdateWorkoutExercise :execrows
UPDATE workout_exercises
SET exercise_order = @exercise_order, sets = @sets, reps = @reps,
    weight = @weight, rpe = @rpe, rir = @rir
WHERE id = @id AND workout_id = @workout_id;

-- name: ListWorkoutExerciseDetails :many
SELECT sqlc.embed(we), e.name AS exercise_name
FROM workout_exercises we
JOIN exercises e ON e.id = we.exercise_id
WHERE we.workout_id = $1
ORDER BY we.exercise_order;

-- name: CopyWorkoutExercises :exec
INSERT INTO workout_exercises (workout_id, exercise_id, exercise_order, sets, reps, weight, rpe, rir)
SELECT @target_workout_id::int, exercise_id, exercise_order, sets, reps, weight, rpe, rir
FROM workout_exercises
WHERE workout_id = @source_workout_id::int;
