package domain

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
