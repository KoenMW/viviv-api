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

type MockQuestionnaireService struct {
	data map[string]*model.Questionnaire
}

func NewMockQuestionnaireService(dataPoints int) ([]uuid.UUID, service.QuestionnaireService) {
	data := make(map[string]*model.Questionnaire)
	ids := make([]uuid.UUID, 0, dataPoints)

	for i := range dataPoints {
		id := uuid.New()
		ids = append(ids, id)

		data[id.String()] = &model.Questionnaire{
			ID:    id,
			Title: fmt.Sprintf("Mock Questionnaire %d", i+1),
			Color: "Green",
		}
	}

	return ids, &MockQuestionnaireService{data: data}
}

func (m *MockQuestionnaireService) Create(ctx context.Context, dto *model.CreateQuestionnaireDTO) (*model.QuestionnaireDTO, error) {
	if dto.Validate() != nil {
		return nil, errors.New("invalid data in DTO")
	}

	newID := uuid.New()
	newQuestionnaire := &model.Questionnaire{
		ID:    newID,
		Title: dto.Title,
		Color: dto.Color,
	}
	m.data[newID.String()] = newQuestionnaire

	dtoResult := &model.QuestionnaireDTO{}
	dtoResult.ReceiveEntity(newQuestionnaire)

	return dtoResult, nil
}

func (m *MockQuestionnaireService) GetByID(ctx context.Context, id uuid.UUID) (*model.QuestionnaireDTO, error) {
	questionnaire, exists := m.data[id.String()]
	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}

	dtoResult := &model.QuestionnaireDTO{}
	dtoResult.ReceiveEntity(questionnaire)

	return dtoResult, nil
}

func (m *MockQuestionnaireService) List(ctx context.Context, page int, pageSize int) ([]*model.ListQuestionnairesDTO, error) {
	questionnaires := make([]*model.ListQuestionnairesDTO, 0, len(m.data))

	index := 0
	start := (page - 1) * pageSize
	end := start + pageSize

	for _, questionnaire := range m.data {
		if index >= start && index < end {
			dto := &model.ListQuestionnairesDTO{
				ID:        questionnaire.ID,
				Title:     questionnaire.Title,
				Color:     questionnaire.Color,
				Questions: 10,
			}
			questionnaires = append(questionnaires, dto)
		}
		index++
	}

	return questionnaires, nil
}

func (m *MockQuestionnaireService) Update(ctx context.Context, id uuid.UUID, dto *model.QuestionnaireDTO) (*model.QuestionnaireDTO, error) {
	_, exists := m.data[id.String()]

	if !exists {
		return nil, errors.New(core.EntityNotFound)
	}

	updatedQuestionnaire := &model.Questionnaire{
		ID:    id,
		Title: dto.Title,
		Color: dto.Color,
	}

	m.data[id.String()] = updatedQuestionnaire
	dtoResult := &model.QuestionnaireDTO{}
	dtoResult.ReceiveEntity(updatedQuestionnaire)

	return dtoResult, nil
}

func (m *MockQuestionnaireService) Delete(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	_, exists := m.data[id.String()]

	if !exists {
		return uuid.Nil, errors.New(core.EntityNotFound)
	}

	delete(m.data, id.String())

	return id, nil
}

func (m *MockQuestionnaireService) Count(ctx context.Context) (int, error) {
	return len(m.data), nil
}
