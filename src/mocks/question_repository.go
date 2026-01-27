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

type MockQuestionRepository struct {
	data map[string]*model.Question
}

func NewMockQuestionRepository(
	dataPoints int,
) ([]uuid.UUID, repository.QuestionRepository) {
	data := make(map[string]*model.Question)
	ids := make([]uuid.UUID, 0, dataPoints)

	for i := range dataPoints {
		id := uuid.New()
		ids = append(ids, id)

		data[id.String()] = &model.Question{
			ID:              id,
			TopicID:         uuid.New(),
			QuestionnaireID: uuid.New(),
			Content:         "Mock Question " + string(rune(i+1)),
		}
	}

	return ids, &MockQuestionRepository{data: data}
}

func (m *MockQuestionRepository) GetDB(ctx context.Context) (*bun.DB, error) {
	return nil, nil
}

func (m *MockQuestionRepository) Create(
	ctx context.Context,
	entity *model.Question,
) (*model.Question, error) {
	m.data[entity.ID.String()] = entity
	return entity, nil
}

func (m *MockQuestionRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.Question, error) {
	question, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}
	return question, nil
}

func (m *MockQuestionRepository) List(
	ctx context.Context,
	page int,
	pageSize int,
) ([]*model.Question, error) {
	questions := make([]*model.Question, 0, len(m.data))

	index := 0
	start := (page - 1) * pageSize
	end := start + pageSize

	for _, question := range m.data {
		if index >= start && index < end {
			questions = append(questions, question)
		}
		index++
	}

	return questions, nil
}

func (m *MockQuestionRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	entity *model.Question,
) (*model.Question, error) {
	_, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}

	m.data[id.String()] = entity
	return entity, nil
}

func (m *MockQuestionRepository) Delete(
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

func (m *MockQuestionRepository) Count(ctx context.Context) (int, error) {
	return len(m.data), nil
}
