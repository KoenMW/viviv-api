package repository

import "go-api/src/domain/model"

type QuestionnaireRepository interface {
	BaseRepository[*model.Questionnaire]
}
