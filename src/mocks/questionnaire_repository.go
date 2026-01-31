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

type MockQuestionnaireRepository struct {
	data map[string]*model.Questionnaire
}

func NewMockQuestionnaireRepository(dataPoints int) ([]uuid.UUID, repository.QuestionnaireRepository) {
	data := make(map[string]*model.Questionnaire)
	ids := make([]uuid.UUID, 0, dataPoints)
	for i := range dataPoints {
		id := uuid.New()
		ids = append(ids, id)
		data[id.String()] = &model.Questionnaire{
			ID:    id,
			Title: "Mock Questionnaire " + string(rune(i+1)),
			Color: "Red",
		}
	}

	return ids, &MockQuestionnaireRepository{data: data}
}

func (m *MockQuestionnaireRepository) GetDB(ctx context.Context) (*bun.DB, error) {
	return nil, nil
}

func (m *MockQuestionnaireRepository) Create(ctx context.Context, entity *model.Questionnaire) (*model.Questionnaire, error) {
	m.data[entity.ID.String()] = entity
	return entity, nil
}

func (m *MockQuestionnaireRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Questionnaire, error) {
	questionnaire, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}
	return questionnaire, nil
}

func (m *MockQuestionnaireRepository) List(ctx context.Context, page int, pageSize int) ([]*model.ListQuestionnairesDTO, error) {
	questionnaires := make([]*model.ListQuestionnairesDTO, 0, len(m.data))
	index := 0
	start := (page - 1) * pageSize
	end := start + pageSize
	for _, questionnaire := range m.data {
		if index >= start && index < end {
			questionnaires = append(questionnaires, &model.ListQuestionnairesDTO{
				ID:        questionnaire.ID,
				Title:     questionnaire.Title,
				Questions: len(questionnaire.Questions),
				Color:     questionnaire.Color,
			})
		}
		index++
	}
	return questionnaires, nil
}

func (m *MockQuestionnaireRepository) Update(ctx context.Context, id uuid.UUID, entity *model.Questionnaire) (*model.Questionnaire, error) {
	_, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}
	m.data[id.String()] = entity
	return entity, nil
}

func (m *MockQuestionnaireRepository) Delete(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	_, exists := m.data[id.String()]
	if !exists {
		return uuid.Nil, errors.New(core.EntityNotFound)
	}
	delete(m.data, id.String())
	return id, nil
}

func (m *MockQuestionnaireRepository) Count(ctx context.Context) (int, error) {
	return len(m.data), nil
}
