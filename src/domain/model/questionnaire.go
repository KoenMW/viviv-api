package model

import (
	"errors"
	"go-api/src/domain/core"
	"time"

	"github.com/google/uuid"
)

type Questionnaire struct {
	_         struct{}   `bun:"table:questionnaires"`
	ID        uuid.UUID  `bun:"id,pk,type:uuid"`
	Title     string     `bun:"title,notnull"`
	Questions []Question `bun:"rel:has-many,join:id=questionnaire_id"`
	Color     core.Color `bun:"color,notnull"`
	CreatedAt time.Time  `bun:"created_at,notnull,default:current_timestamp"`
	UpdatedAt time.Time  `bun:"updated_at,notnull,default:current_timestamp"`
}

func (q *Questionnaire) SetID(id uuid.UUID) {
	q.ID = id
}

func (q *Questionnaire) SetCreatedAt() {
	q.CreatedAt = time.Now().UTC()
}

func (q *Questionnaire) SetUpdatedAt() {
	q.UpdatedAt = time.Now().UTC()
}

type QuestionnaireDTO struct {
	ID        uuid.UUID     `json:"id"`
	Title     string        `json:"title"`
	Questions []QuestionDTO `json:"questions"`
	Color     core.Color    `json:"color"`
}

func (dto *QuestionnaireDTO) GetID() uuid.UUID {
	return dto.ID
}

func (dto *QuestionnaireDTO) ApplyToEntity(entity *Questionnaire) {
	entity.Title = dto.Title
	entity.Color = dto.Color
	entity.Questions = make([]Question, len(dto.Questions))
	for i, questionDTO := range dto.Questions {
		var question Question
		questionDTO.ApplyToEntity(&question)
		entity.Questions[i] = question
	}
}

func (dto *QuestionnaireDTO) ReceiveEntity(entity *Questionnaire) {
	dto.ID = entity.ID
	dto.Title = entity.Title
	dto.Color = entity.Color
	dto.Questions = make([]QuestionDTO, len(entity.Questions))
	for i, question := range entity.Questions {
		var questionDTO QuestionDTO
		questionDTO.ReceiveEntity(&question)
		dto.Questions[i] = questionDTO
	}
}

func (dto *QuestionnaireDTO) Validate() error {
	if dto.Title == "" {
		return errors.New(core.EmptyTitle)
	}
	if dto.Color == "" {
		return errors.New(core.EmptyColor)
	}
	for i := range dto.Questions {
		if err := dto.Questions[i].Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateQuestionnaireDTO struct {
	Title string     `json:"title"`
	Color core.Color `json:"color"`
}

func (dto *CreateQuestionnaireDTO) Validate() error {
	if dto.Title == "" {
		return errors.New(core.EmptyTitle)
	}
	if dto.Color == "" {
		return errors.New(core.EmptyColor)
	}
	return nil
}

func (dto *CreateQuestionnaireDTO) ApplyToEntity(entity *Questionnaire) {
	entity.Title = dto.Title
	entity.Color = dto.Color
}

type ListQuestionnairesDTO struct {
	ID        uuid.UUID  `json:"id"`
	Title     string     `json:"title"`
	Questions int        `json:"questions"`
	Color     core.Color `json:"color"`
}
