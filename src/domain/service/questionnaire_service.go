package service

import (
	"go-api/src/domain/model"
	"go-api/src/ports/repository"

	"go-api/src/ports/service"
)

type QuestionnaireService struct {
	*BaseService[*model.Questionnaire, *model.QuestionnaireDTO, *model.CreateQuestionnaireDTO, repository.BaseRepository[*model.Questionnaire]]
}

func NewQuestionnaireService(
	repo repository.BaseRepository[*model.Questionnaire],
) service.QuestionnaireService {
	return &QuestionnaireService{
		BaseService: &BaseService[*model.Questionnaire, *model.QuestionnaireDTO, *model.CreateQuestionnaireDTO, repository.BaseRepository[*model.Questionnaire]]{
			repo: repo,
		},
	}
}
