package rest

import (
	"go-api/src/domain/model"
	authMiddleware "go-api/src/ports/auth"
	"go-api/src/ports/service"
	"net/http"
)

type TopicHandler struct {
	*Basehandler[*model.Topic, *model.TopicDTO, *model.CreateTopicDTO, service.TopicService]
}

func RegisterTopicHandler(mux *http.ServeMux, auth authMiddleware.AuthMiddleware, s service.TopicService) {
	handler := &TopicHandler{
		Basehandler: &Basehandler[*model.Topic, *model.TopicDTO, *model.CreateTopicDTO, service.TopicService]{
			service: s,
		},
	}

	// ! still needs auth middleware integration
	RegisterCRUD(mux, "/topics", handler)
}
