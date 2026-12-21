package domain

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

type ExerciseList []ExerciseOutput
