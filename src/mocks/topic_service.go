package mocks

import (
	"context"
	"errors"
	"fmt"
	"go-api/src/domain/core"
	"go-api/src/domain/model"
	"go-api/src/ports/service"

	"github.com/google/uuid"
)

type MockTopicService struct {
	data map[string]*model.Topic
}

func NewMockTopicService(
	dataPoints int,
) ([]uuid.UUID, service.TopicService) {
	data := make(map[string]*model.Topic)
	ids := make([]uuid.UUID, 0, dataPoints)

	for i := range dataPoints {
		id := uuid.New()
		ids = append(ids, id)

		data[id.String()] = &model.Topic{
			ID:    id,
			Name:  fmt.Sprintf("mock topic %v", i+1),
			Color: "#FF5733",
		}
	}

	return ids, &MockTopicService{data: data}
}

func (m *MockTopicService) Create(
	ctx context.Context,
	dto *model.CreateTopicDTO,
) (*model.TopicDTO, error) {
	if dto.Validate() != nil {
		return nil, errors.New("invalid data in DTO")
	}

	newID := uuid.New()
	newTopic := &model.Topic{
		ID:    newID,
		Name:  dto.Name,
		Color: dto.Color,
	}

	m.data[newID.String()] = newTopic

	dtoResult := &model.TopicDTO{}
	dtoResult.ReceiveEntity(newTopic)

	return dtoResult, nil
}

func (m *MockTopicService) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.TopicDTO, error) {
	topic, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}

	dtoResult := &model.TopicDTO{}
	dtoResult.ReceiveEntity(topic)

	return dtoResult, nil
}

func (m *MockTopicService) List(
	ctx context.Context,
	page int,
	pageSize int,
) ([]*model.TopicDTO, error) {
	topics := make([]*model.TopicDTO, 0, len(m.data))

	index := 0
	start := (page - 1) * pageSize
	end := start + pageSize

	for _, topic := range m.data {
		if index >= start && index < end {
			dto := &model.TopicDTO{}
			dto.ReceiveEntity(topic)
			topics = append(topics, dto)
		}
		index++
	}

	return topics, nil
}

func (m *MockTopicService) Update(
	ctx context.Context,
	id uuid.UUID,
	dto *model.TopicDTO,
) (*model.TopicDTO, error) {
	_, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}

	updatedTopic := &model.Topic{
		ID:    id,
		Name:  dto.Name,
		Color: dto.Color,
	}

	m.data[id.String()] = updatedTopic

	dtoResult := &model.TopicDTO{}
	dtoResult.ReceiveEntity(updatedTopic)

	return dtoResult, nil
}

func (m *MockTopicService) Delete(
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

func (m *MockTopicService) Count(ctx context.Context) (int, error) {
	return len(m.data), nil
}
