package db

import (
	"go-api/src/domain/model"

	dbPort "go-api/src/ports/db"
	repoPort "go-api/src/ports/repository"
)

type QuestionRepository struct {
	*BaseRepository[*model.Question]
}

func NewQuestionRepository(db dbPort.DB) repoPort.QuestionRepository {
	return &QuestionRepository{
		BaseRepository: NewBaseRepository[*model.Question](db),
	}
}
