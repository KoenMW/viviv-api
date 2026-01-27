package db

import (
	"go-api/src/domain/model"

	dbPort "go-api/src/ports/db"
	"go-api/src/ports/repository"
)

type QuestionRepository struct {
	repository.BaseRepository[*model.Question]
}

func NewQuestionRepository(db dbPort.DB) repository.QuestionRepository {
	return &QuestionRepository{
		BaseRepository: NewBaseRepository[*model.Question](db),
	}
}
