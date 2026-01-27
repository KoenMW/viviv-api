package db_test

import (
	"context"
	"go-api/src/adaptors/db"
	"go-api/src/domain/model"
	"go-api/src/mocks"
	"testing"
	"time"

	"github.com/google/uuid"
)

func setupTopicRepo(t *testing.T) (*db.TopicRepository, context.Context) {
	t.Helper()

	ctx := context.Background()
	adapter := mocks.NewDBAdapterMock(t)

	repo := db.NewTopicRepository(adapter).(*db.TopicRepository)
	return repo, ctx
}

func newTestTopic() *model.Topic {
	return &model.Topic{
		ID:        uuid.New(),
		Name:      "Topic-" + uuid.NewString(),
		Color:     "blue",
		CreatedAt: time.Now().UTC(),
	}
}

func newTestTopicWithName(name string) *model.Topic {
	return &model.Topic{
		ID:        uuid.New(),
		Name:      name,
		Color:     "blue",
		CreatedAt: time.Now().UTC(),
	}
}

func TestTopicRepository_Create(t *testing.T) {
	repo, ctx := setupTopicRepo(t)
	topic := newTestTopic()

	created, err := repo.Create(ctx, topic)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if created.ID == uuid.Nil {
		t.Fatalf("expected ID to be set")
	}
}

func TestTopicRepository_GetByID(t *testing.T) {
	repo, ctx := setupTopicRepo(t)
	topic := newTestTopic()

	_, err := repo.Create(ctx, topic)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	found, err := repo.GetByID(ctx, topic.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}

	if found.Name != topic.Name {
		t.Errorf("expected name %q, got %q", topic.Name, found.Name)
	}
}

func TestTopicRepository_Update(t *testing.T) {
	repo, ctx := setupTopicRepo(t)
	topic := newTestTopic()

	_, err := repo.Create(ctx, topic)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	topic.Name = "Updated Topic"
	topic.Color = "green"

	_, err = repo.Update(ctx, topic.ID, topic)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	updated, err := repo.GetByID(ctx, topic.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}

	if updated.Name != "Updated Topic" || updated.Color != "green" {
		t.Errorf("update not persisted, got %+v", updated)
	}
}

func TestTopicRepository_List(t *testing.T) {
	repo, ctx := setupTopicRepo(t)

	_, _ = repo.Create(ctx, newTestTopic())
	_, _ = repo.Create(ctx, newTestTopic())

	list, err := repo.List(ctx, 10, 1)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}

	if len(list) != 8 {
		t.Errorf("expected 8 rows, got %d", len(list))
	}
}

func TestTopicRepository_Count(t *testing.T) {
	repo, ctx := setupTopicRepo(t)

	_, _ = repo.Create(ctx, newTestTopic())
	_, _ = repo.Create(ctx, newTestTopic())

	count, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("count failed: %v", err)
	}

	if count != 8 {
		t.Errorf("expected count 8, got %d", count)
	}
}

func TestTopicRepository_Delete(t *testing.T) {
	repo, ctx := setupTopicRepo(t)
	topic := newTestTopic()

	_, err := repo.Create(ctx, topic)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	deletedID, err := repo.Delete(ctx, topic.ID)
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	if deletedID != topic.ID {
		t.Errorf("expected deleted ID %v, got %v", topic.ID, deletedID)
	}

	_, err = repo.GetByID(ctx, topic.ID)
	if err == nil {
		t.Errorf("expected error when fetching deleted topic")
	}
}
