package service

import (
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
	"go-api/src/ports/service"
)

type TopicService struct {
	*BaseService[*model.Topic, *model.TopicDTO, *model.CreateTopicDTO, repository.BaseRepository[*model.Topic]]
}

func NewTopicService(repo repository.TopicRepository) service.TopicService {
	return &TopicService{
		BaseService: &BaseService[*model.Topic, *model.TopicDTO, *model.CreateTopicDTO, repository.BaseRepository[*model.Topic]]{
			repo: repo,
		},
	}
}
