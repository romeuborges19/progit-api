package domain

type WorkoutExerciseCreate struct {
	ExerciseID uint
	RPE        *float32
	Weight     *float32
	RIR        *float32
}

type WorkoutExercise struct {
	ID        uint           `json:"id"`
	WorkoutID uint           `json:"workout_id"`
	Exercise  ExerciseOutput `json:"exercise"`
	RPE       *float32       `json:"rpe"`
	Weight    *float32       `json:"weight"`
	RIR       *float32       `json:"rir"`
}
