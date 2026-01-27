package db

import (
	"go-api/src/domain/model"

	dbPort "go-api/src/ports/db"
	repoPort "go-api/src/ports/repository"
)

type TopicRepository struct {
	*BaseRepository[*model.Topic]
}

func NewTopicRepository(db dbPort.DB) repoPort.TopicRepository {
	return &TopicRepository{
		BaseRepository: NewBaseRepository[*model.Topic](db),
	}
}
