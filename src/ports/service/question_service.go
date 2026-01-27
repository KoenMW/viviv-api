package service

import (
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
)

type QuestionService interface {
	BaseService[*model.Question, *model.QuestionDTO, *model.CreateQuestionDTO, repository.BaseRepository[*model.Question]]
}
