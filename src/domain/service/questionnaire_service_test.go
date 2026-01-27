package service_test

import (
	"context"
	"go-api/src/domain/model"
	"go-api/src/domain/service"
	"go-api/src/mocks"
	servicePort "go-api/src/ports/service"
	"testing"

	"github.com/google/uuid"
)

func createTestQuestionnaireService() ([]uuid.UUID, servicePort.QuestionnaireService) {
	ids, mockRepo := mocks.NewMockQuestionnaireRepository(3)
	questionnaireService := service.NewQuestionnaireService(mockRepo)
	return ids, questionnaireService
}

func TestQuestionnaireGetById(t *testing.T) {
	t.Parallel()
	ids, service := createTestQuestionnaireService()
	for _, id := range ids {
		ctx := context.Background()
		_, err := service.GetByID(ctx, id)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	}

	nonExistentID := uuid.New()
	ctx := context.Background()

	_, err := service.GetByID(ctx, nonExistentID)
	if err == nil {
		t.Errorf("Expected error for non-existent ID, got nil")
	}
}

func TestCreateQuestionnaire(t *testing.T) {
	t.Parallel()
	_, service := createTestQuestionnaireService()
	ctx := context.Background()
	newQuestionnaire := &model.CreateQuestionnaireDTO{
		Title: "New Questionnaire",
		Color: "Blue",
	}

	created, err := service.Create(ctx, newQuestionnaire)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if created.ID == uuid.Nil {
		t.Errorf("Expected valid ID, got %v", created.ID)
	}
}

func TestInvalidCreateQuestionnaire(t *testing.T) {
	t.Parallel()
	_, service := createTestQuestionnaireService()
	ctx := context.Background()

	invalidQuestionnaire := &model.CreateQuestionnaireDTO{
		Title: "",
		Color: "Blue",
	}

	_, err := service.Create(ctx, invalidQuestionnaire)
	if err == nil {
		t.Errorf("Expected error for invalid questionnaire, got nil")
	}

	invalidQuestionnaire = &model.CreateQuestionnaireDTO{
		Title: "Valid Title",
		Color: "",
	}

	_, err = service.Create(ctx, invalidQuestionnaire)
	if err == nil {
		t.Errorf("Expected error for invalid questionnaire, got nil")
	}
}

func TestListQuestionnaires(t *testing.T) {
	t.Parallel()
	_, service := createTestQuestionnaireService()
	ctx := context.Background()
	questionnaires, err := service.List(ctx, 1, 10)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(questionnaires) == 0 {
		t.Errorf("Expected some questionnaires, got 0")
	}
}

func TestUpdateQuestionnaire(t *testing.T) {
	t.Parallel()
	ids, service := createTestQuestionnaireService()
	ctx := context.Background()
	idToUpdate := ids[0]
	updateDTO := &model.QuestionnaireDTO{
		Title: "Updated Title",
		Color: "Green",
	}

	updated, err := service.Update(ctx, idToUpdate, updateDTO)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if updated.Title != "Updated Title" || updated.Color != "Green" {
		t.Errorf("Expected updated values, got %v", updated)
	}
}

func TestInvalidUpdateQuestionnaire(t *testing.T) {
	t.Parallel()

	ids, service := createTestQuestionnaireService()
	ctx := context.Background()
	idToUpdate := ids[0]

	invalidUpdateDTO := &model.QuestionnaireDTO{
		Title: "",
		Color: "Green",
	}

	_, err := service.Update(ctx, idToUpdate, invalidUpdateDTO)
	if err == nil {
		t.Errorf("Expected error for invalid update, got nil")
	}

	invalidUpdateDTO = &model.QuestionnaireDTO{
		Title: "Valid Title",
		Color: "",
	}

	_, err = service.Update(ctx, idToUpdate, invalidUpdateDTO)
	if err == nil {
		t.Errorf("Expected error for invalid update, got nil")
	}
}

func TestDeleteQuestionnaire(t *testing.T) {
	t.Parallel()

	ids, service := createTestQuestionnaireService()
	ctx := context.Background()
	idToDelete := ids[0]

	deletedID, err := service.Delete(ctx, idToDelete)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if deletedID != idToDelete {
		t.Errorf("Expected deleted ID %v, got %v", idToDelete, deletedID)
	}

	_, err = service.GetByID(ctx, idToDelete)
	if err == nil {
		t.Errorf("Expected error for deleted ID, got nil")
	}
}

func TestDeleteNonExistentQuestionnaire(t *testing.T) {
	t.Parallel()

	_, service := createTestQuestionnaireService()
	ctx := context.Background()
	nonExistentID := uuid.New()

	_, err := service.Delete(ctx, nonExistentID)
	if err == nil {
		t.Errorf("Expected error for non-existent ID, got nil")
	}
}

func TestQuestionnaireGetDeletedId(t *testing.T) {
	t.Parallel()
	ids, service := createTestQuestionnaireService()
	ctx := context.Background()

	idToDelete := ids[0]
	deletedID, err := service.Delete(ctx, idToDelete)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if deletedID != idToDelete {
		t.Errorf("Expected deleted ID %v, got %v", idToDelete, deletedID)
	}

	_, err = service.GetByID(ctx, idToDelete)
	if err == nil {
		t.Errorf("Expected error for deleted ID, got nil")
	}
}
