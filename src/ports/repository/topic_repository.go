package repository

import "go-api/src/domain/model"

type TopicRepository interface {
	BaseRepository[*model.Topic]
}
