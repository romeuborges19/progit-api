package domain

import (
	"context"

	"main/internal/db"
)

type ProgramCreate struct {
	Name string `json:"name"`
}

type Program struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type TrainingBlockCreate struct {
	Name string `json:"name"`
}

type TrainingBlock struct {
	ID      int32   `json:"id"`
	Name    string  `json:"name"`
	Program Program `json:"program"`
}

type TrainingWeekCreate struct {
	Name string `json:"name"`
}

type TrainingWeek struct {
	ID            int32         `json:"id"`
	Name          string        `json:"name"`
	TrainingBlock TrainingBlock `json:"training_block"`
}

type WorkoutCreate struct {
	Name  string `json:"name"`
	Focus string `json:"focus"`
}

type Workout struct {
	ID           int32        `json:"id"`
	Name         string       `json:"name"`
	Focus        string       `json:"focus"`
	TrainingWeek TrainingWeek `json:"training_week"`
}

type WorkoutSetCreate struct {
	ExerciseID    int32    `json:"exercise_id"`
	ExerciseOrder int32    `json:"exercise_order"`
	SetNumber     int32    `json:"set_number"`
	Reps          int32    `json:"reps"`
	Weight        *float64 `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
}

type WorkoutSet struct {
	ID            int32    `json:"id"`
	WorkoutID     int32    `json:"workout_id"`
	ExerciseID    int32    `json:"exercise_id"`
	ExerciseOrder int32    `json:"exercise_order"`
	SetNumber     int32    `json:"set_number"`
	Reps          int32    `json:"reps"`
	Weight        *float64 `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
}

func (s *Service) ListPrograms(ctx context.Context) ([]Program, error) {
	rows, err := s.queries.ListPrograms(ctx)
	if err != nil {
		return nil, s.translate(err)
	}
	programs := make([]Program, 0, len(rows))
	for _, row := range rows {
		programs = append(programs, Program(row))
	}
	return programs, nil
}

func (s *Service) CreateProgram(ctx context.Context, in ProgramCreate) (Program, error) {
	if err := s.requireName(in.Name); err != nil {
		return Program{}, err
	}
	row, err := s.queries.CreateProgram(ctx, in.Name)
	if err != nil {
		return Program{}, s.translate(err)
	}
	return Program(row), nil
}

func (s *Service) CreateTrainingBlock(ctx context.Context, programID int32, in TrainingBlockCreate) (TrainingBlock, error) {
	program, err := s.queries.GetProgram(ctx, programID)
	if err != nil {
		return TrainingBlock{}, s.translate(err)
	}
	if err := s.requireName(in.Name); err != nil {
		return TrainingBlock{}, err
	}

	block, err := s.queries.CreateTrainingBlock(ctx, db.CreateTrainingBlockParams{
		Name:      in.Name,
		ProgramID: program.ID,
	})
	if err != nil {
		return TrainingBlock{}, s.translate(err)
	}
	return TrainingBlock{ID: block.ID, Name: block.Name, Program: Program(program)}, nil
}

func (s *Service) CreateTrainingWeek(ctx context.Context, programID, blockID int32, in TrainingWeekCreate) (TrainingWeek, error) {
	parent, err := s.queries.GetTrainingBlockInProgram(ctx, db.GetTrainingBlockInProgramParams{
		BlockID:   blockID,
		ProgramID: programID,
	})
	if err != nil {
		return TrainingWeek{}, s.translate(err)
	}
	if err := s.requireName(in.Name); err != nil {
		return TrainingWeek{}, err
	}

	week, err := s.queries.CreateTrainingWeek(ctx, db.CreateTrainingWeekParams{
		Name:            in.Name,
		TrainingBlockID: parent.ID,
	})
	if err != nil {
		return TrainingWeek{}, s.translate(err)
	}
	return TrainingWeek{
		ID:   week.ID,
		Name: week.Name,
		TrainingBlock: TrainingBlock{
			ID:      parent.ID,
			Name:    parent.Name,
			Program: Program{ID: parent.ProgramID, Name: parent.ProgramName},
		},
	}, nil
}

func (s *Service) CreateWorkout(ctx context.Context, programID, blockID, weekID int32, in WorkoutCreate) (Workout, error) {
	parent, err := s.queries.GetTrainingWeekInBlock(ctx, db.GetTrainingWeekInBlockParams{
		WeekID:    weekID,
		BlockID:   blockID,
		ProgramID: programID,
	})
	if err != nil {
		return Workout{}, s.translate(err)
	}
	if err := s.requireName(in.Name); err != nil {
		return Workout{}, err
	}

	workout, err := s.queries.CreateWorkout(ctx, db.CreateWorkoutParams{
		Name:           in.Name,
		Focus:          in.Focus,
		TrainingWeekID: parent.ID,
	})
	if err != nil {
		return Workout{}, s.translate(err)
	}
	return Workout{
		ID:    workout.ID,
		Name:  workout.Name,
		Focus: workout.Focus,
		TrainingWeek: TrainingWeek{
			ID:   parent.ID,
			Name: parent.Name,
			TrainingBlock: TrainingBlock{
				ID:      parent.BlockID,
				Name:    parent.BlockName,
				Program: Program{ID: parent.ProgramID, Name: parent.ProgramName},
			},
		},
	}, nil
}

func (s *Service) CreateWorkoutSet(ctx context.Context, workoutID int32, in WorkoutSetCreate) (WorkoutSet, error) {
	if _, err := s.queries.GetWorkout(ctx, workoutID); err != nil {
		return WorkoutSet{}, s.translate(err)
	}

	row, err := s.queries.CreateWorkoutSet(ctx, db.CreateWorkoutSetParams{
		WorkoutID:     workoutID,
		ExerciseID:    in.ExerciseID,
		ExerciseOrder: in.ExerciseOrder,
		SetNumber:     in.SetNumber,
		Reps:          in.Reps,
		Weight:        in.Weight,
		RPE:           in.RPE,
		RIR:           in.RIR,
	})
	if err != nil {
		return WorkoutSet{}, s.translate(err)
	}
	return WorkoutSet(row), nil
}
