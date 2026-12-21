package domain

type ProgramCreate struct {
	Name string
}

type Program struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type ProgramList []Program
