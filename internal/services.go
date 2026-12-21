package internal

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"main/internal/domain"

	"gorm.io/gorm"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
)

type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) Service {
	return Service{DB: db}
}

func (s Service) GetProgramById(ctx context.Context, id uint) (domain.Program, error) {
	var p Program
	if err := s.scanOne(ctx, &p, "SELECT id, name FROM programs WHERE id = ?", id); err != nil {
		return domain.Program{}, err
	}
	return domain.Program(p), nil
}

func (s Service) FindTrainingBlockWithProgram(ctx context.Context, id uint, programId uint) (domain.TrainingBlock, error) {
	program, err := s.GetProgramById(ctx, programId)
	if err != nil {
		return domain.TrainingBlock{}, err
	}

	var t TrainingBlock
	err = s.scanOne(ctx, &t,
		"SELECT id, name, program_id FROM training_blocks WHERE id = ? AND program_id = ?",
		id,
		program.ID,
	)
	if err != nil {
		return domain.TrainingBlock{}, err
	}

	return domain.TrainingBlock{
		ID:      t.ID,
		Name:    t.Name,
		Program: program,
	}, nil
}

func (s Service) FindTrainingWeekWithProgram(ctx context.Context, id uint, blockId uint, programId uint) (domain.TrainingWeek, error) {
	block, err := s.FindTrainingBlockWithProgram(ctx, blockId, programId)
	if err != nil {
		return domain.TrainingWeek{}, err
	}

	var t TrainingWeek
	err = s.scanOne(ctx, &t,
		"SELECT id, name, training_block_id FROM training_weeks WHERE id = ? AND training_block_id = ?",
		id,
		block.ID,
	)
	if err != nil {
		return domain.TrainingWeek{}, err
	}

	return domain.TrainingWeek{
		ID:            t.ID,
		Name:          t.Name,
		TrainingBlock: block,
	}, nil
}

func (s Service) ListPrograms(ctx context.Context) (domain.ProgramList, error) {
	var programs []Program
	err := s.DB.WithContext(ctx).Raw("SELECT id, name FROM programs ORDER BY id").Scan(&programs).Error
	if err != nil {
		return nil, err
	}

	programsDTO := make(domain.ProgramList, 0, len(programs))
	for _, p := range programs {
		programsDTO = append(programsDTO, domain.Program(p))
	}

	return programsDTO, nil
}

func (s Service) CreateProgram(ctx context.Context, program domain.ProgramCreate) (domain.Program, error) {
	if err := s.requireName(program.Name); err != nil {
		return domain.Program{}, err
	}

	p := Program{Name: program.Name}
	if err := s.DB.WithContext(ctx).Create(&p).Error; err != nil {
		return domain.Program{}, err
	}

	return domain.Program(p), nil
}

func (s Service) CreateTrainingBlock(ctx context.Context, trainingBlock domain.TrainingBlockCreate, program domain.Program) (domain.TrainingBlock, error) {
	if err := s.requireName(trainingBlock.Name); err != nil {
		return domain.TrainingBlock{}, err
	}

	t := TrainingBlock{
		Name:      trainingBlock.Name,
		ProgramID: program.ID,
	}
	if err := s.DB.WithContext(ctx).Create(&t).Error; err != nil {
		return domain.TrainingBlock{}, err
	}

	return domain.TrainingBlock{
		ID:      t.ID,
		Name:    t.Name,
		Program: program,
	}, nil
}

func (s Service) CreateTrainingWeek(ctx context.Context, trainingWeek domain.TrainingWeekCreate, trainingBlock domain.TrainingBlock) (domain.TrainingWeek, error) {
	if err := s.requireName(trainingWeek.Name); err != nil {
		return domain.TrainingWeek{}, err
	}

	w := TrainingWeek{
		Name:            trainingWeek.Name,
		TrainingBlockID: trainingBlock.ID,
	}
	if err := s.DB.WithContext(ctx).Create(&w).Error; err != nil {
		return domain.TrainingWeek{}, err
	}

	return domain.TrainingWeek{
		ID:            w.ID,
		Name:          w.Name,
		TrainingBlock: trainingBlock,
	}, nil
}

func (s Service) CreateWorkout(ctx context.Context, workout domain.WorkoutCreate, week domain.TrainingWeek) (domain.Workout, error) {
	if err := s.requireName(workout.Name); err != nil {
		return domain.Workout{}, err
	}

	w := Workout{
		Name:           workout.Name,
		Focus:          workout.Focus,
		TrainingWeekID: week.ID,
	}
	if err := s.DB.WithContext(ctx).Create(&w).Error; err != nil {
		return domain.Workout{}, err
	}

	return domain.Workout{
		ID:           w.ID,
		Name:         w.Name,
		Focus:        w.Focus,
		TrainingWeek: week,
	}, nil
}

func (s Service) CreateMuscle(ctx context.Context, muscle domain.MuscleCreate) (domain.Muscle, error) {
	if err := s.requireName(muscle.Name); err != nil {
		return domain.Muscle{}, err
	}

	m := Muscle{Name: muscle.Name}
	if err := s.DB.WithContext(ctx).Create(&m).Error; err != nil {
		return domain.Muscle{}, err
	}

	return domain.Muscle(m), nil
}

func (s Service) ListExercises(ctx context.Context) (domain.ExerciseList, error) {
	var exercises []Exercise
	err := s.DB.WithContext(ctx).Raw("SELECT id, name FROM exercises ORDER BY id").Scan(&exercises).Error
	if err != nil {
		return nil, err
	}

	exercisesDto := make(domain.ExerciseList, 0, len(exercises))
	for _, e := range exercises {
		exercisesDto = append(exercisesDto, domain.ExerciseOutput(e))
	}

	return exercisesDto, nil
}

func (s Service) ListMuscles(ctx context.Context) (domain.MuscleList, error) {
	var muscles []Muscle
	err := s.DB.WithContext(ctx).Raw("SELECT id, name FROM muscles ORDER BY id").Scan(&muscles).Error
	if err != nil {
		return nil, err
	}

	musclesDTOs := make(domain.MuscleList, 0, len(muscles))
	for _, m := range muscles {
		musclesDTOs = append(musclesDTOs, domain.Muscle(m))
	}

	return musclesDTOs, nil
}

func (s Service) CreateExercise(ctx context.Context, exercise domain.ExerciseCreate) (domain.Exercise, error) {
	if err := s.requireName(exercise.Name); err != nil {
		return domain.Exercise{}, err
	}

	var created domain.Exercise
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		e := Exercise{Name: exercise.Name}
		if err := tx.Create(&e).Error; err != nil {
			return err
		}

		muscles, err := Service{DB: tx}.linkMuscles(e.ID, exercise.TargetedMuscles)
		if err != nil {
			return err
		}

		created = domain.Exercise{
			ID:              e.ID,
			Name:            e.Name,
			TargetedMuscles: muscles,
		}
		return nil
	})
	if err != nil {
		return domain.Exercise{}, err
	}

	return created, nil
}

func (s Service) GetWorkoutById(ctx context.Context, id uint) (domain.Workout, error) {
	var w Workout
	err := s.scanOne(ctx, &w, "SELECT id, name, focus, training_week_id FROM workouts WHERE id = ?", id)
	if err != nil {
		return domain.Workout{}, err
	}

	return domain.Workout{
		ID:    w.ID,
		Name:  w.Name,
		Focus: w.Focus,
	}, nil
}

func (s Service) AddExerciseToWorkout(ctx context.Context, we domain.WorkoutExerciseCreate, workoutId uint) (domain.WorkoutExercise, error) {
	workout, err := s.GetWorkoutById(ctx, workoutId)
	if err != nil {
		return domain.WorkoutExercise{}, err
	}

	var e Exercise
	err = s.scanOne(ctx, &e, "SELECT id, name FROM exercises WHERE id = ?", we.ExerciseID)
	if errors.Is(err, ErrNotFound) {
		return domain.WorkoutExercise{}, fmt.Errorf("%w: exercise %d not found", ErrInvalidInput, we.ExerciseID)
	}
	if err != nil {
		return domain.WorkoutExercise{}, err
	}

	workoutExercise := WorkoutExercise{
		WorkoutID:  workout.ID,
		ExerciseID: e.ID,
		RIR:        we.RIR,
		RPE:        we.RPE,
		Weight:     we.Weight,
	}
	if err := s.DB.WithContext(ctx).Create(&workoutExercise).Error; err != nil {
		return domain.WorkoutExercise{}, err
	}

	return domain.WorkoutExercise{
		ID:        workoutExercise.ID,
		WorkoutID: workout.ID,
		Exercise:  domain.ExerciseOutput(e),
		RIR:       workoutExercise.RIR,
		RPE:       workoutExercise.RPE,
		Weight:    workoutExercise.Weight,
	}, nil
}

func (s Service) linkMuscles(exerciseID uint, muscleIDs []uint) (domain.MuscleList, error) {
	ids := slices.Compact(slices.Sorted(slices.Values(muscleIDs)))
	muscles := make(domain.MuscleList, 0, len(ids))
	if len(ids) == 0 {
		return muscles, nil
	}

	var found []Muscle
	err := s.DB.Raw("SELECT id, name FROM muscles WHERE id IN ? ORDER BY id", ids).Scan(&found).Error
	if err != nil {
		return nil, err
	}
	if len(found) != len(ids) {
		return nil, fmt.Errorf("%w: muscles %v not found", ErrInvalidInput, s.missingMuscles(ids, found))
	}

	relations := make([]ExerciseMuscle, 0, len(found))
	for _, m := range found {
		relations = append(relations, ExerciseMuscle{ExerciseID: exerciseID, MuscleID: m.ID})
		muscles = append(muscles, domain.Muscle(m))
	}
	if err := s.DB.Create(&relations).Error; err != nil {
		return nil, err
	}

	return muscles, nil
}

func (s Service) missingMuscles(ids []uint, found []Muscle) []uint {
	return slices.DeleteFunc(slices.Clone(ids), func(id uint) bool {
		return slices.ContainsFunc(found, func(m Muscle) bool { return m.ID == id })
	})
}

func (s Service) scanOne(ctx context.Context, dest any, query string, args ...any) error {
	result := s.DB.WithContext(ctx).Raw(query, args...).Scan(dest)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s Service) requireName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	return nil
}
