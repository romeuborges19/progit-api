package internal

import "time"

type Program struct {
	ID   uint
	Name string
}

type TrainingBlock struct {
	ID        uint
	Name      string
	ProgramID uint
	Program   Program
}

type Exercise struct {
	ID   uint
	Name string
}

type Muscle struct {
	ID   uint
	Name string
}

type TrainingWeek struct {
	ID              uint
	Name            string
	TrainingBlockID uint
	TrainingBlock   TrainingBlock
}

type Workout struct {
	ID             uint
	Name           string
	Focus          string
	TrainingWeekID uint
	TrainingWeek   TrainingWeek
}

type WorkoutExercise struct {
	ID         uint
	RPE        *float32
	Weight     *float32
	RIR        *float32
	WorkoutID  uint
	Workout    Workout
	ExerciseID uint
	Exercise   Exercise
}

type Session struct {
	ID                uint
	RPE               *float32
	Weight            *float32
	RIR               *float32
	Notes             *string
	SessionDate       *time.Time
	WorkoutExerciseID uint
	WorkoutExercise   WorkoutExercise
}

type ExerciseMuscle struct {
	ID         uint
	ExerciseID uint
	Exercise   Exercise
	MuscleID   uint
	Muscle     Muscle
	Percentage float32
}
