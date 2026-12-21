package domain

type MuscleCreate struct {
	Name string
}

type Muscle struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type MuscleList []Muscle
