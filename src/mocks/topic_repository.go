package mocks

import (
	"context"
	"errors"
	"go-api/src/domain/core"
	"go-api/src/domain/model"
	"go-api/src/ports/repository"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type MockTopicRepository struct {
	data map[string]*model.Topic
}

func NewMockTopicRepository(
	dataPoints int,
) ([]uuid.UUID, repository.TopicRepository) {
	data := make(map[string]*model.Topic)
	ids := make([]uuid.UUID, 0, dataPoints)

	for i := range dataPoints {
		id := uuid.New()
		ids = append(ids, id)

		data[id.String()] = &model.Topic{
			ID:    id,
			Name:  "Mock Topic " + string(rune(i+1)),
			Color: "Red",
		}
	}

	return ids, &MockTopicRepository{data: data}
}

func (m *MockTopicRepository) GetDB(ctx context.Context) (*bun.DB, error) {
	return nil, nil
}

func (m *MockTopicRepository) Create(
	ctx context.Context,
	entity *model.Topic,
) (*model.Topic, error) {
	m.data[entity.ID.String()] = entity
	return entity, nil
}

func (m *MockTopicRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.Topic, error) {
	topic, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}
	return topic, nil
}

func (m *MockTopicRepository) List(
	ctx context.Context,
	page int,
	pageSize int,
) ([]*model.Topic, error) {
	topics := make([]*model.Topic, 0, len(m.data))

	index := 0
	start := (page - 1) * pageSize
	end := start + pageSize

	for _, topic := range m.data {
		if index >= start && index < end {
			topics = append(topics, topic)
		}
		index++
	}

	return topics, nil
}

func (m *MockTopicRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	entity *model.Topic,
) (*model.Topic, error) {
	_, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}

	m.data[id.String()] = entity
	return entity, nil
}

func (m *MockTopicRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) (uuid.UUID, error) {
	_, exists := m.data[id.String()]
	if !exists {
		return uuid.Nil, errors.New(core.EntityNotFound)
	}

	delete(m.data, id.String())
	return id, nil
}

func (m *MockTopicRepository) Count(ctx context.Context) (int, error) {
	return len(m.data), nil
}
