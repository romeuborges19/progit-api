package domain

type TrainingBlockCreate struct {
	Name string
}

type TrainingBlock struct {
	ID      uint    `json:"id"`
	Name    string  `json:"name"`
	Program Program `json:"program"`
}
