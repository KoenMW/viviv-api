package rest

import (
	"go-api/src/domain/model"
	"go-api/src/ports/service"

	"go-api/src/ports/handler"
)

type QuestionnaireHandler struct {
	*Basehandler[*model.Questionnaire, *model.QuestionnaireDTO, *model.CreateQuestionnaireDTO, service.QuestionnaireService]
}

func NewQuestionnaireHandler(svc service.QuestionnaireService) handler.Basehandler {
	return &QuestionnaireHandler{
		Basehandler: &Basehandler[*model.Questionnaire, *model.QuestionnaireDTO, *model.CreateQuestionnaireDTO, service.QuestionnaireService]{
			service: svc,
		},
	}
}
