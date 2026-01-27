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

func createTestQuestionService() ([]uuid.UUID, servicePort.QuestionService) {
	ids, mockRepo := mocks.NewMockQuestionRepository(3)
	questionService := service.NewQuestionService(mockRepo)
	return ids, questionService
}

func TestQuestionGetById(t *testing.T) {
	t.Parallel()

	ids, service := createTestQuestionService()
	ctx := context.Background()

	for _, id := range ids {
		_, err := service.GetByID(ctx, id)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	}

	nonExistentID := uuid.New()
	_, err := service.GetByID(ctx, nonExistentID)
	if err == nil {
		t.Errorf("Expected error for non-existent ID, got nil")
	}
}

func TestCreateQuestion(t *testing.T) {
	t.Parallel()

	_, service := createTestQuestionService()
	ctx := context.Background()

	newQuestion := &model.CreateQuestionDTO{
		TopicID:         uuid.New(),
		QuestionnaireID: uuid.New(),
		Content:         "What is Go?",
	}

	created, err := service.Create(ctx, newQuestion)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if created.ID == uuid.Nil {
		t.Errorf("Expected valid ID, got %v", created.ID)
	}
}

func TestInvalidCreateQuestion(t *testing.T) {
	t.Parallel()

	_, service := createTestQuestionService()
	ctx := context.Background()

	invalidQuestion := &model.CreateQuestionDTO{
		TopicID:         uuid.New(),
		QuestionnaireID: uuid.New(),
		Content:         "",
	}

	_, err := service.Create(ctx, invalidQuestion)
	if err == nil {
		t.Errorf("Expected error for invalid question, got nil")
	}

	invalidQuestion = &model.CreateQuestionDTO{
		TopicID:         uuid.Nil,
		QuestionnaireID: uuid.New(),
		Content:         "Valid content",
	}

	_, err = service.Create(ctx, invalidQuestion)
	if err == nil {
		t.Errorf("Expected error for invalid question, got nil")
	}

	invalidQuestion = &model.CreateQuestionDTO{
		TopicID:         uuid.New(),
		QuestionnaireID: uuid.Nil,
		Content:         "Valid content",
	}

	_, err = service.Create(ctx, invalidQuestion)
	if err == nil {
		t.Errorf("Expected error for invalid question, got nil")
	}
}

func TestListQuestions(t *testing.T) {
	t.Parallel()

	_, service := createTestQuestionService()
	ctx := context.Background()

	questions, err := service.List(ctx, 1, 10)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(questions) == 0 {
		t.Errorf("Expected some questions, got 0")
	}
}

func TestUpdateQuestion(t *testing.T) {
	t.Parallel()

	ids, service := createTestQuestionService()
	ctx := context.Background()

	idToUpdate := ids[0]
	updateDTO := &model.QuestionDTO{
		ID:              idToUpdate,
		TopicID:         uuid.New(),
		QuestionnaireID: uuid.New(),
		Content:         "Updated content",
	}

	updated, err := service.Update(ctx, idToUpdate, updateDTO)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if updated.Content != "Updated content" {
		t.Errorf("Expected updated content, got %v", updated.Content)
	}
}

func TestInvalidUpdateQuestion(t *testing.T) {
	t.Parallel()

	ids, service := createTestQuestionService()
	ctx := context.Background()

	idToUpdate := ids[0]

	invalidUpdateDTO := &model.QuestionDTO{
		ID:              idToUpdate,
		TopicID:         uuid.New(),
		QuestionnaireID: uuid.New(),
		Content:         "",
	}

	_, err := service.Update(ctx, idToUpdate, invalidUpdateDTO)
	if err == nil {
		t.Errorf("Expected error for invalid update, got nil")
	}
}

func TestDeleteQuestion(t *testing.T) {
	t.Parallel()

	ids, service := createTestQuestionService()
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

func TestDeleteNonExistentQuestion(t *testing.T) {
	t.Parallel()

	_, service := createTestQuestionService()
	ctx := context.Background()

	nonExistentID := uuid.New()
	_, err := service.Delete(ctx, nonExistentID)
	if err == nil {
		t.Errorf("Expected error for non-existent ID, got nil")
	}
}

func TestQuestionGetDeletedId(t *testing.T) {
	t.Parallel()

	ids, service := createTestQuestionService()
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
