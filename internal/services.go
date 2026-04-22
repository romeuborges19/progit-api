package internal

import (
	"log"
	"main/internal/domain"

	"gorm.io/gorm"
)

type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

func (s Service) CreateProgram(program domain.ProgramCreate) domain.Program {
	p := Program{Name: program.Name}
	err := s.DB.Create(&p).Error
	if err != nil {
		log.Fatal(err)
	}

	res := domain.Program{ID: p.ID, Name: p.Name}
	return res
}
