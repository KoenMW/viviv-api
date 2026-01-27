package service

import (
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
)

type TopicService interface {
	BaseService[*model.Topic, *model.TopicDTO, *model.CreateTopicDTO, repository.BaseRepository[*model.Topic]]
}
