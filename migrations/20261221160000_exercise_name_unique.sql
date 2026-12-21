-- +goose Up
UPDATE exercises SET name = btrim(name) WHERE name <> btrim(name) AND btrim(name) <> '';

CREATE TEMP TABLE exercise_duplicates AS
SELECT id AS duplicate_id, keep_id
FROM (SELECT id, min(id) OVER (PARTITION BY lower(name)) AS keep_id FROM exercises) grouped
WHERE id <> keep_id;

UPDATE workout_exercises we SET exercise_id = d.keep_id
FROM exercise_duplicates d WHERE we.exercise_id = d.duplicate_id;

UPDATE session_sets ss SET exercise_id = d.keep_id
FROM exercise_duplicates d WHERE ss.exercise_id = d.duplicate_id;

DELETE FROM exercise_muscles em
USING (
    SELECT em.id,
           row_number() OVER (
               PARTITION BY coalesce(d.keep_id, em.exercise_id), em.muscle_id
               ORDER BY (d.keep_id IS NULL) DESC, em.id
           ) AS position
    FROM exercise_muscles em
    LEFT JOIN exercise_duplicates d ON d.duplicate_id = em.exercise_id
) ranked, exercise_duplicates d
WHERE em.id = ranked.id AND ranked.position > 1 AND em.exercise_id = d.duplicate_id;

UPDATE exercise_muscles em SET exercise_id = d.keep_id
FROM exercise_duplicates d WHERE em.exercise_id = d.duplicate_id;

DELETE FROM exercises e USING exercise_duplicates d WHERE e.id = d.duplicate_id;

DROP TABLE exercise_duplicates;

CREATE UNIQUE INDEX exercises_name_key ON exercises (lower(name));

-- +goose Down
DROP INDEX exercises_name_key;
