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

type MockQuestionService struct {
	data map[string]*model.Question
}

func NewMockQuestionService(dataPoints int) ([]uuid.UUID, service.QuestionService) {
	data := make(map[string]*model.Question)
	ids := make([]uuid.UUID, 0, dataPoints)

	for i := range dataPoints {
		id := uuid.New()
		ids = append(ids, id)

		data[id.String()] = &model.Question{
			ID:              id,
			TopicID:         uuid.New(),
			QuestionnaireID: uuid.New(),
			Content:         fmt.Sprintf("mock content %v", i+1),
		}
	}

	return ids, &MockQuestionService{data: data}
}

func (m *MockQuestionService) Create(ctx context.Context, dto *model.CreateQuestionDTO) (*model.QuestionDTO, error) {
	if dto.Validate() != nil {
		return nil, errors.New("invalid data in DTO")
	}

	newID := uuid.New()
	newQuestion := &model.Question{
		ID:      newID,
		Content: "new content",
	}
	m.data[newID.String()] = newQuestion

	dtoResult := &model.QuestionDTO{}
	dtoResult.ReceiveEntity(newQuestion)

	return dtoResult, nil
}

func (m *MockQuestionService) GetByID(ctx context.Context, id uuid.UUID) (*model.QuestionDTO, error) {
	Question, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}

	dtoResult := &model.QuestionDTO{}
	dtoResult.ReceiveEntity(Question)

	return dtoResult, nil
}

func (m *MockQuestionService) List(ctx context.Context, page int, pageSize int) ([]*model.QuestionDTO, error) {
	Questions := make([]*model.QuestionDTO, 0, len(m.data))

	index := 0
	start := (page - 1) * pageSize
	end := start + pageSize

	for _, Question := range m.data {
		if index >= start && index < end {
			dto := &model.QuestionDTO{}
			dto.ReceiveEntity(Question)
			Questions = append(Questions, dto)
		}
		index++
	}

	return Questions, nil
}

func (m *MockQuestionService) Update(ctx context.Context, id uuid.UUID, dto *model.QuestionDTO) (*model.QuestionDTO, error) {
	_, exists := m.data[id.String()]

	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}

	updatedQuestion := &model.Question{
		ID:      id,
		Content: dto.Content,
	}

	m.data[id.String()] = updatedQuestion
	dtoResult := &model.QuestionDTO{}
	dtoResult.ReceiveEntity(updatedQuestion)

	return dtoResult, nil
}

func (m *MockQuestionService) Delete(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	_, exists := m.data[id.String()]

	if !exists {
		return uuid.Nil, errors.New(core.EntityNotFound)
	}

	delete(m.data, id.String())

	return id, nil
}

func (m *MockQuestionService) Count(ctx context.Context) (int, error) {
	return len(m.data), nil
}
