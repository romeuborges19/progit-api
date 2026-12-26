package app

import (
	"context"
	"errors"
	"slices"

	"main/internal/db"
)

type CatalogService struct {
	base
}

type MuscleCreate struct {
	Name string `json:"name"`
}

type Muscle struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type ExerciseCreate struct {
	Name      string  `json:"name"`
	MuscleIDs []int32 `json:"muscle_ids"`
}

type Exercise struct {
	ID      int32    `json:"id"`
	Name    string   `json:"name"`
	Muscles []Muscle `json:"muscles,omitempty"`
}

func (s *CatalogService) CreateMuscle(ctx context.Context, in MuscleCreate) (Muscle, error) {
	if err := s.requireName(&in.Name); err != nil {
		return Muscle{}, err
	}
	row, err := s.queries.CreateMuscle(ctx, in.Name)
	if err != nil {
		return Muscle{}, s.translate(err)
	}
	return Muscle(row), nil
}

func (s *CatalogService) ListMuscles(ctx context.Context) ([]Muscle, error) {
	rows, err := s.queries.ListMuscles(ctx)
	if err != nil {
		return nil, s.translate(err)
	}
	return s.toMuscles(rows), nil
}

func (s *CatalogService) ListExercises(ctx context.Context) ([]Exercise, error) {
	rows, err := s.queries.ListExercises(ctx)
	if err != nil {
		return nil, s.translate(err)
	}
	exercises := make([]Exercise, 0, len(rows))
	for _, row := range rows {
		exercises = append(exercises, Exercise{ID: row.ID, Name: row.Name})
	}
	return exercises, nil
}

func (s *CatalogService) CreateExercise(ctx context.Context, in ExerciseCreate) (Exercise, error) {
	if err := s.requireName(&in.Name); err != nil {
		return Exercise{}, err
	}

	ids := slices.Compact(slices.Sorted(slices.Values(in.MuscleIDs)))
	var created Exercise
	err := s.inTx(ctx, func(q *db.Queries) error {
		muscles, err := q.ListMusclesByIDs(ctx, ids)
		if err != nil {
			return err
		}
		if len(muscles) != len(ids) {
			return ErrInvalidInput.New("muscle_not_found", "muscles %v not found", s.missingMuscles(ids, muscles))
		}

		exercise, err := q.CreateExercise(ctx, in.Name)
		if err != nil {
			return err
		}
		err = q.LinkExerciseMuscles(ctx, db.LinkExerciseMusclesParams{ExerciseID: exercise.ID, MuscleIds: ids})
		if err != nil {
			return err
		}

		created = Exercise{ID: exercise.ID, Name: exercise.Name, Muscles: s.toMuscles(muscles)}
		return nil
	})
	if err != nil {
		err = s.translate(err)
		if errors.Is(err, ErrConflict) {
			return Exercise{}, ErrConflict.New("exercise_already_exists", "exercise %q already exists", in.Name)
		}
		return Exercise{}, err
	}
	return created, nil
}

func (s *CatalogService) toMuscles(rows []db.Muscle) []Muscle {
	muscles := make([]Muscle, 0, len(rows))
	for _, row := range rows {
		muscles = append(muscles, Muscle(row))
	}
	return muscles
}

func (s *CatalogService) missingMuscles(ids []int32, found []db.Muscle) []int32 {
	return slices.DeleteFunc(slices.Clone(ids), func(id int32) bool {
		return slices.ContainsFunc(found, func(m db.Muscle) bool { return m.ID == id })
	})
}
