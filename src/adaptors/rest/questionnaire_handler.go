package rest

import (
	"go-api/src/domain/model"
	authMiddleware "go-api/src/ports/auth"
	"go-api/src/ports/service"
	"net/http"
)

type QuestionnaireHandler struct {
	*Basehandler[*model.Questionnaire, *model.QuestionnaireDTO, *model.CreateQuestionnaireDTO, service.QuestionnaireService]
}

func RegisterQuestionnaireHandler(mux *http.ServeMux, auth authMiddleware.AuthMiddleware, s service.QuestionnaireService) {
	handler := &QuestionnaireHandler{
		Basehandler: &Basehandler[*model.Questionnaire, *model.QuestionnaireDTO, *model.CreateQuestionnaireDTO, service.QuestionnaireService]{
			service: s,
		},
	}

	// ! still needs auth middleware integration
	RegisterCRUD(mux, "/questionnaires", handler)
}
