package domain

type ProgramCreate struct {
	Name string
}

type Program struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type TrainingBlockCreate struct {
	Name string
}

type TrainingBlock struct {
	ID      uint    `json:"id"`
	Name    string  `json:"name"`
	Program Program `json:"program"`
}

type TrainingWeekCreate struct {
	Name string
}

type TrainingWeek struct {
	ID            uint          `json:"id"`
	Name          string        `json:"name"`
	TrainingBlock TrainingBlock `json:"training_block"`
}

type WorkoutCreate struct {
	Name  string
	Focus string
}

type Workout struct {
	ID           uint         `json:"id"`
	Name         string       `json:"name"`
	Focus        string       `json:"focus"`
	TrainingWeek TrainingWeek `json:"training_week"`
}

type MuscleCreate struct {
	Name string
}

type Muscle struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type ExerciseCreate struct {
	Name            string
	TargetedMuscles []uint
}

type Exercise struct {
	ID              uint     `json:"id"`
	Name            string   `json:"name"`
	TargetedMuscles []Muscle `json:"muscles"`
}

type ExerciseOutput struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type WorkoutExerciseCreate struct {
	ExerciseID uint
	RPE        float32
	Weight     float32
	RIR        float32
}

type WorkoutExercise struct {
	ID       uint
	Exercise ExerciseOutput
	Workout  Workout
	RPE      float32
	Weight   float32
	RIR      float32
}
