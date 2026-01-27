package rest

import (
	"go-api/src/domain/model"
	authMiddleware "go-api/src/ports/auth"
	"go-api/src/ports/service"
	"net/http"
)

type QuestionHandler struct {
	*Basehandler[*model.Question, *model.QuestionDTO, *model.CreateQuestionDTO, service.QuestionService]
}

func RegisterQuestionHandler(mux *http.ServeMux, auth authMiddleware.AuthMiddleware, s service.QuestionService) {
	handler := &QuestionHandler{
		Basehandler: &Basehandler[*model.Question, *model.QuestionDTO, *model.CreateQuestionDTO, service.QuestionService]{
			service: s,
		},
	}

	// ! still needs auth middleware integration
	RegisterCRUD(mux, "/questions", handler)
}
