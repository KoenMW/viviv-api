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

func createTestTopicService() ([]uuid.UUID, servicePort.TopicService) {
	ids, mockRepo := mocks.NewMockTopicRepository(3)
	topicService := service.NewTopicService(mockRepo)
	return ids, topicService
}

func TestTopicGetByID(t *testing.T) {
	t.Parallel()

	ids, service := createTestTopicService()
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

func TestCreateTopic(t *testing.T) {
	t.Parallel()

	_, service := createTestTopicService()
	ctx := context.Background()

	newTopic := &model.CreateTopicDTO{
		Name:  "New Topic",
		Color: "#0000FF",
	}

	created, err := service.Create(ctx, newTopic)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if created.ID == uuid.Nil {
		t.Errorf("Expected valid ID, got %v", created.ID)
	}
}

func TestInvalidCreateTopic(t *testing.T) {
	t.Parallel()

	_, service := createTestTopicService()
	ctx := context.Background()

	invalidTopic := &model.CreateTopicDTO{
		Name:  "",
		Color: "#0000FF",
	}

	_, err := service.Create(ctx, invalidTopic)
	if err == nil {
		t.Errorf("Expected error for invalid topic, got nil")
	}

	invalidTopic = &model.CreateTopicDTO{
		Name:  "Valid Name",
		Color: "",
	}

	_, err = service.Create(ctx, invalidTopic)
	if err == nil {
		t.Errorf("Expected error for invalid topic, got nil")
	}
}

func TestListTopics(t *testing.T) {
	t.Parallel()

	_, service := createTestTopicService()
	ctx := context.Background()

	topics, err := service.List(ctx, 1, 10)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(topics) == 0 {
		t.Errorf("Expected some topics, got 0")
	}
}

func TestUpdateTopic(t *testing.T) {
	t.Parallel()

	ids, service := createTestTopicService()
	ctx := context.Background()

	idToUpdate := ids[0]
	updateDTO := &model.TopicDTO{
		Name:  "Updated Topic",
		Color: "#00FF00",
	}

	updated, err := service.Update(ctx, idToUpdate, updateDTO)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if updated.Name != "Updated Topic" || updated.Color != "#00FF00" {
		t.Errorf("Expected updated values, got %v", updated)
	}
}

func TestInvalidUpdateTopic(t *testing.T) {
	t.Parallel()

	ids, service := createTestTopicService()
	ctx := context.Background()

	idToUpdate := ids[0]

	invalidUpdateDTO := &model.TopicDTO{
		Name:  "",
		Color: "#00FF00",
	}

	_, err := service.Update(ctx, idToUpdate, invalidUpdateDTO)
	if err == nil {
		t.Errorf("Expected error for invalid update, got nil")
	}

	invalidUpdateDTO = &model.TopicDTO{
		Name:  "Valid Name",
		Color: "",
	}

	_, err = service.Update(ctx, idToUpdate, invalidUpdateDTO)
	if err == nil {
		t.Errorf("Expected error for invalid update, got nil")
	}
}

func TestDeleteTopic(t *testing.T) {
	t.Parallel()

	ids, service := createTestTopicService()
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

func TestDeleteNonExistentTopic(t *testing.T) {
	t.Parallel()

	_, service := createTestTopicService()
	ctx := context.Background()

	nonExistentID := uuid.New()
	_, err := service.Delete(ctx, nonExistentID)
	if err == nil {
		t.Errorf("Expected error for non-existent ID, got nil")
	}
}

func TestTopicGetDeletedID(t *testing.T) {
	t.Parallel()

	ids, service := createTestTopicService()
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
