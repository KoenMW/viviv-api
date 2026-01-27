package model

import (
	"errors"
	"go-api/src/domain/core"
	"time"

	"github.com/google/uuid"
)

type Question struct {
	_               struct{}       `bun:"table:questions"`
	ID              uuid.UUID      `bun:"id,pk,type:uuid"`
	TopicID         uuid.UUID      `bun:"topic_id,type:uuid,notnull"`
	QuestionnaireID uuid.UUID      `bun:"questionnaire_id,type:uuid,notnull"`
	Topic           *Topic         `bun:"rel:belongs-to,join:topic_id=id" json:"topic,omitempty"`
	Questionnaire   *Questionnaire `bun:"rel:belongs-to,join:questionnaire_id=id"`
	Content         string         `bun:"content,notnull"`
	CreatedAt       time.Time      `bun:"created_at,notnull,default:current_timestamp"`
	UpdatedAt       time.Time      `bun:"updated_at,notnull,default:current_timestamp"`
}

func (q *Question) SetID(id uuid.UUID) {
	q.ID = id
}

func (q *Question) GetID() uuid.UUID {
	return q.ID
}

func (q *Question) SetCreatedAt() {
	q.CreatedAt = time.Now().UTC()
}

func (q *Question) SetUpdatedAt() {
	q.UpdatedAt = time.Now().UTC()
}

type QuestionDTO struct {
	ID              uuid.UUID `json:"id"`
	TopicID         uuid.UUID `json:"topic_id"`
	QuestionnaireID uuid.UUID `json:"questionnaire_id"`
	Content         string    `json:"content"`
}

func (dto *QuestionDTO) GetID() uuid.UUID {
	return dto.ID
}

func (dto *QuestionDTO) ApplyToEntity(entity *Question) {
	entity.TopicID = dto.TopicID
	entity.QuestionnaireID = dto.QuestionnaireID
	entity.Content = dto.Content
}

func (dto *QuestionDTO) ReceiveEntity(entity *Question) {
	dto.ID = entity.ID
	dto.TopicID = entity.TopicID
	dto.QuestionnaireID = entity.QuestionnaireID
	dto.Content = entity.Content
}

func (dto *QuestionDTO) Validate() error {
	if dto.TopicID == uuid.Nil {
		return errors.New(core.InvalidTopicID)
	}
	if dto.Content == "" {
		return errors.New(core.EmptyContent)
	}
	if dto.QuestionnaireID == uuid.Nil {
		return errors.New(core.InvalidQuestionnaireID)
	}
	return nil
}

type CreateQuestionDTO struct {
	TopicID         uuid.UUID `json:"topic_id"`
	QuestionnaireID uuid.UUID `json:"questionnaire_id"`
	Content         string    `json:"content"`
}

func (dto *CreateQuestionDTO) Validate() error {
	if dto.TopicID == uuid.Nil {
		return errors.New(core.InvalidTopicID)
	}
	if dto.Content == "" {
		return errors.New(core.EmptyContent)
	}
	if dto.QuestionnaireID == uuid.Nil {
		return errors.New(core.InvalidQuestionnaireID)
	}
	return nil
}

func (dto *CreateQuestionDTO) ApplyToEntity(entity *Question) {
	entity.TopicID = dto.TopicID
	entity.QuestionnaireID = dto.QuestionnaireID
	entity.Content = dto.Content
}
