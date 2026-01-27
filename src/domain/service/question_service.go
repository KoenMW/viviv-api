package service

import (
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
	"go-api/src/ports/service"
)

type QuestionService struct {
	*BaseService[*model.Question, *model.QuestionDTO, *model.CreateQuestionDTO, repository.QuestionRepository]
}

func NewQuestionService(repo repository.QuestionRepository) service.QuestionService {
	return &QuestionService{
		BaseService: &BaseService[*model.Question, *model.QuestionDTO, *model.CreateQuestionDTO, repository.QuestionRepository]{
			repo: repo,
		},
	}
}
