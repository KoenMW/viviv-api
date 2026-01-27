package rest

import (
	"go-api/src/domain/model"
	"go-api/src/ports/service"

	"go-api/src/ports/handler"
)

type TopicHandler struct {
	*Basehandler[*model.Topic, *model.TopicDTO, *model.CreateTopicDTO, service.TopicService]
}

func NewTopicHandler(svc service.TopicService) handler.Basehandler {
	return &TopicHandler{
		Basehandler: &Basehandler[*model.Topic, *model.TopicDTO, *model.CreateTopicDTO, service.TopicService]{
			service: svc,
		},
	}
}
