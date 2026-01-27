package repository

import "go-api/src/domain/model"

type QuestionRepository interface {
	BaseRepository[*model.Question]
}
