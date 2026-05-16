package internal

import (
	"log"
	"main/internal/domain"

	"gorm.io/gorm"
)

type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

func (s Service) GetProgramById(id string) domain.Program {
	var p Program
	s.DB.Raw("SELECT id, name FROM programs WHERE id = ?", id).Scan(&p)
	return domain.Program(p)
}

func (s Service) FindTrainingBlockWithProgram(id string, programId string) domain.TrainingBlock {
	program := s.GetProgramById(programId)
	if program == (domain.Program{}) {
		return domain.TrainingBlock{}
	}

	var t TrainingBlock
	result := s.DB.Raw(
		"SELECT id, name, program_id FROM training_blocks WHERE id = ? AND program_id = ?;",
		id,
		program.ID,
	).Scan(&t)
	if result.RowsAffected == 0 {
		return domain.TrainingBlock{}
	}

	return domain.TrainingBlock{
		ID:      t.ID,
		Name:    t.Name,
		Program: program,
	}
}

func (s Service) FindTrainingWeekWithProgram(id string, blockId string, programId string) domain.TrainingWeek {
	block := s.FindTrainingBlockWithProgram(blockId, programId)
	if block == (domain.TrainingBlock{}) {
		return domain.TrainingWeek{}
	}

	var t TrainingWeek
	result := s.DB.Raw(
		"SELECT id, name, program_id FROM training_weeks WHERE id = ? AND training_block_id = ?;",
		id,
		block.ID,
	).Scan(&t)
	if result.RowsAffected == 0 {
		return domain.TrainingWeek{}
	}

	return domain.TrainingWeek{
		ID:            t.ID,
		Name:          t.Name,
		TrainingBlock: block,
	}
}

func (s Service) ListPrograms() []domain.Program {
	var programs []Program
	err := s.DB.Raw("SELECT id, name FROM programs").Scan(&programs).Error
	if err != nil {
		log.Fatal(err)
	}

	var programsDTO []domain.Program
	for _, p := range programs {
		programsDTO = append(programsDTO, domain.Program(p))

	}

	return programsDTO
}

func (s Service) CreateProgram(program domain.ProgramCreate) domain.Program {
	p := Program{Name: program.Name}
	err := s.DB.Create(&p).Error
	if err != nil {
		log.Fatal(err)
	}

	return domain.Program(p)
}

func (s Service) CreateTrainingBlock(training_block domain.TrainingBlockCreate, program domain.Program) domain.TrainingBlock {
	t := TrainingBlock{
		Name:      training_block.Name,
		ProgramID: program.ID,
	}

	err := s.DB.Create(&t).Error
	if err != nil {
		log.Fatal(err)
	}

	return domain.TrainingBlock{
		ID:      t.ID,
		Name:    t.Name,
		Program: program,
	}
}

func (s Service) CreateTrainingWeek(training_week domain.TrainingWeekCreate, training_block domain.TrainingBlock) domain.TrainingWeek {
	w := TrainingWeek{
		Name:            training_week.Name,
		TrainingBlockID: training_block.ID,
	}

	err := s.DB.Create(&w).Error
	if err != nil {
		log.Fatal(err)
	}

	return domain.TrainingWeek{
		ID:            w.ID,
		Name:          w.Name,
		TrainingBlock: training_block,
	}
}

func (s Service) CreateWorkout(workout domain.WorkoutCreate, week domain.TrainingWeek) domain.Workout {
	w := Workout{
		Name:           workout.Name,
		TrainingWeekID: week.ID,
	}

	err := s.DB.Create(&w).Error
	if err != nil {
		log.Fatal(err)
	}

	return domain.Workout{
		ID:           w.ID,
		Name:         w.Name,
		Focus:        w.Focus,
		TrainingWeek: week,
	}
}

func (s Service) CreateMuscle(muscle domain.MuscleCreate) (domain.Muscle, error) {
	m := Muscle{Name: muscle.Name}

	err := s.DB.Create(&m).Error
	if err != nil {
		return domain.Muscle{}, err
	}

	return domain.Muscle(m), nil
}

func (s Service) ListExercises() ([]domain.ExerciseOutput, error) {
	var exercises []Exercise
	err := s.DB.Raw("SELECT id, name FROM exercises").Scan(&exercises).Error
	if err != nil {
		return []domain.ExerciseOutput{}, err
	}

	var exercisesDto []domain.ExerciseOutput
	for _, e := range exercises {
		exercisesDto = append(exercisesDto, domain.ExerciseOutput(e))
	}

	return exercisesDto, nil
}

func (s Service) ListMuscles() ([]domain.Muscle, error) {
	var muscles []Muscle
	err := s.DB.Raw("SELECT id, name FROM muscles").Scan(&muscles).Error
	if err != nil {
		return []domain.Muscle{}, err
	}

	var musclesDTOs []domain.Muscle
	for _, m := range muscles {
		musclesDTOs = append(musclesDTOs, domain.Muscle(m))
	}

	return musclesDTOs, nil
}

func (s Service) CreateExerciseMuscle(exercise Exercise, muscleIds []uint) ([]domain.Muscle, error) {
	var muscles []domain.Muscle
	for _, id := range muscleIds {
		var m Muscle
		err := s.DB.Raw("SELECT id, name FROM muscles WHERE id = ?", id).Scan(&m).Error
		if err != nil {
			return []domain.Muscle{}, err
		}

		relation := ExerciseMuscle{Exercise: exercise, Muscle: m}
		err = s.DB.Create(&relation).Error
		if err != nil {
			return []domain.Muscle{}, err
		}

		muscles = append(muscles, domain.Muscle(m))
	}

	return muscles, nil
}

func (s Service) CreateExercise(exercise domain.ExerciseCreate) (domain.Exercise, error) {
	e := Exercise{Name: exercise.Name}

	err := s.DB.Create(&e).Error
	if err != nil {
		return domain.Exercise{}, err
	}

	muscles, err := s.CreateExerciseMuscle(e, exercise.TargetedMuscles)
	if err != nil {
		return domain.Exercise{}, err
	}

	return domain.Exercise{
		ID:              e.ID,
		Name:            e.Name,
		TargetedMuscles: muscles,
	}, nil
}

func (s Service) GetWorkoutById(id string) (domain.Workout, error) {
	var workout Workout
	err := s.DB.Raw(
		"SELECT id, name, focus, training_week_id FROM workouts WHERE id = ?",
		id,
	).Scan(&workout).Error
	if err != nil {
		return domain.Workout{}, err
	}

	return domain.Workout(workout), err
}

func (s Service) AddExerciseToWorkout(we domain.WorkoutExerciseCreate, workoutId string) (domain.WorkoutExercise, error) {
	workout, err := s.GetWorkoutById(workoutId)
	if err != nil {
		return nil, err
	}

	workoutExercise := WorkoutExercise{
		WorkoutID:  workout.ID,
		ExerciseID: we.ExerciseID,
		RIR:        &we.RIR,
		RPE:        &we.RPE,
		Weight:     &we.Weight,
	}
	err = s.DB.Create(&workoutExercise).Error
	if err != nil {
		return nil, err
	}

	return domain.WorkoutExercise{
		ID:       workoutExercise.ID,
		Exercise: domain.ExerciseOutput(workoutExercise.Exercise),
		RIR:      *workoutExercise.RIR,
		RPE:      *workoutExercise.RPE,
		Weight:   *workoutExercise.Weight,
	}, nil
}
