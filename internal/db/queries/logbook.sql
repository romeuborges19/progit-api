-- name: CreateSession :one
INSERT INTO sessions (workout_id, started_at, notes)
VALUES (@workout_id, COALESCE(sqlc.narg('started_at')::timestamptz, now()), sqlc.narg('notes'))
RETURNING *;

-- name: GetSession :one
SELECT * FROM sessions WHERE id = $1;

-- name: FinishSession :one
UPDATE sessions
SET finished_at = COALESCE(sqlc.narg('finished_at')::timestamptz, now())
WHERE id = @id
RETURNING *;

-- name: CreateSessionSet :one
INSERT INTO session_sets (session_id, exercise_id, workout_set_id, exercise_order, set_number, reps, weight, rpe, rir, notes)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;
