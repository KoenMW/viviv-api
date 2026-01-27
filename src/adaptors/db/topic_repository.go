package db

import (
	"go-api/src/domain/model"

	dbPort "go-api/src/ports/db"
	"go-api/src/ports/repository"
)

type TopicRepository struct {
	repository.BaseRepository[*model.Topic]
}

func NewTopicRepository(db dbPort.DB) repository.TopicRepository {
	return &TopicRepository{
		BaseRepository: NewBaseRepository[*model.Topic](db),
	}
}
