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
