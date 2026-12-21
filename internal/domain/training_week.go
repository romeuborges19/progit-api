package domain

type TrainingWeekCreate struct {
	Name string
}

type TrainingWeek struct {
	ID            uint          `json:"id"`
	Name          string        `json:"name"`
	TrainingBlock TrainingBlock `json:"training_block"`
}
