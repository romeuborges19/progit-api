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

func (s Service) GetProgramById(id string) domain.Program {
	var p Program
	s.DB.Raw("SELECT id, name FROM programs WHERE id = ?", id).Scan(&p)
	return domain.Program(p)
}

func (s Service) CreateProgram(program domain.ProgramCreate) domain.Program {
	p := Program{Name: program.Name}
	err := s.DB.Create(&p).Error
	if err != nil {
		log.Fatal(err)
	}

	return domain.Program(p)
}

func (s Service) CreateTrainingBlock(training_block domain.TrainingBlockCreate, program domain.Program) domain.TrainingBlock {
	t := TrainingBlock{
		Name:      training_block.Name,
		ProgramID: program.ID,
	}

	err := s.DB.Create(&t).Error
	if err != nil {
		log.Fatal(err)
	}

	return domain.TrainingBlock{
		ID:      t.ID,
		Name:    t.Name,
		Program: program,
	}
}
