package model

import (
	"errors"
	"go-api/src/domain/core"
	"time"

	"github.com/google/uuid"
)

type Topic struct {
	_         struct{}   `bun:"table:topics"`
	ID        uuid.UUID  `bun:"id,pk,type:uuid"`
	Name      string     `bun:"name,notnull,unique"`
	Color     core.Color `bun:"color,notnull"`
	CreatedAt time.Time  `bun:"created_at,notnull,default:current_timestamp"`
	UpdatedAt time.Time  `bun:"updated_at,notnull,default:current_timestamp"`
}

func (t *Topic) SetID(id uuid.UUID) {
	t.ID = id
}

func (t *Topic) SetCreatedAt() {
	t.CreatedAt = time.Now().UTC()
}

func (t *Topic) SetUpdatedAt() {
	t.UpdatedAt = time.Now().UTC()
}

type TopicDTO struct {
	ID    uuid.UUID  `json:"id"`
	Name  string     `json:"name"`
	Color core.Color `json:"color"`
}

func (dto *TopicDTO) GetID() uuid.UUID {
	return dto.ID
}

func (dto *TopicDTO) ApplyToEntity(entity *Topic) {
	entity.Name = dto.Name
	entity.Color = dto.Color
}

func (dto *TopicDTO) RecieveEntity(entity *Topic) {
	dto.ID = entity.ID
	dto.Name = entity.Name
	dto.Color = entity.Color
}

func (dto *TopicDTO) Validate() error {
	if dto.Name == "" {
		return errors.New(core.EmptyName)
	}
	if dto.Color == "" {
		return errors.New(core.EmptyColor)
	}
	return nil
}

type CreateTopicDTO struct {
	Name  string     `json:"name"`
	Color core.Color `json:"color"`
}

func (dto *CreateTopicDTO) Validate() error {
	if dto.Name == "" {
		return errors.New(core.EmptyName)
	}

	if dto.Color == "" {
		return errors.New(core.EmptyColor)
	}

	return nil
}

func (dto *CreateTopicDTO) ApplyToEntity(entity *Topic) {
	entity.Name = dto.Name
	entity.Color = dto.Color
}
