package service

import (
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
)

type QuestionnaireService interface {
	BaseService[*model.Questionnaire, *model.QuestionnaireDTO, *model.CreateQuestionnaireDTO, repository.BaseRepository[*model.Questionnaire]]
}
