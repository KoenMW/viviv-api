package rest

import (
	"go-api/src/domain/model"
	"go-api/src/ports/handler"
	"go-api/src/ports/service"
)

type QuestionHandler struct {
	*Basehandler[*model.Question, *model.QuestionDTO, *model.CreateQuestionDTO, service.QuestionService]
}

func NewQuestionHandler(svc service.QuestionService) handler.Basehandler {
	return &QuestionHandler{
		Basehandler: &Basehandler[*model.Question, *model.QuestionDTO, *model.CreateQuestionDTO, service.QuestionService]{
			service: svc,
		},
	}
}
