package db_test

import (
	"go-api/src/adaptors/db"
	"go-api/src/domain/model"
	"go-api/src/mocks"
	"log"
	"testing"
	"time"

	"github.com/google/uuid"
)

func setupQuestionRepo(t *testing.T) *db.QuestionRepository {
	t.Helper()

	adapter := mocks.NewDBAdapterMock(t)

	repo := db.NewQuestionRepository(adapter).(*db.QuestionRepository)
	return repo
}

func newTestQuestion() *model.Question {
	return &model.Question{
		ID:              uuid.New(),
		TopicID:         uuid.New(),
		QuestionnaireID: uuid.New(),
		Content:         "What is Go?",
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}
}

func TestQuestionRepository_Create(t *testing.T) {
	repo := setupQuestionRepo(t)
	question := newTestQuestion()

	created, err := repo.Create(t.Context(), question)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if created.ID == uuid.Nil {
		t.Fatalf("expected ID to be set")
	}
}

func TestQuestionRepository_GetByID(t *testing.T) {
	repo := setupQuestionRepo(t)
	question := newTestQuestion()

	_, err := repo.Create(t.Context(), question)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	found, err := repo.GetByID(t.Context(), question.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}

	if found.Content != question.Content {
		t.Errorf("expected content %q, got %q", question.Content, found.Content)
	}
}

func TestQuestionRepository_GetByID_NotFound(t *testing.T) {
	repo := setupQuestionRepo(t)
	_, err := repo.GetByID(t.Context(), uuid.New())
	if err == nil {
		t.Fatalf("expected error when fetching non-existent question")
	}
}

func TestQuestionRepository_Update(t *testing.T) {
	repo := setupQuestionRepo(t)
	ctx := t.Context()
	question := newTestQuestion()
	updatedContent := "Updated content"

	_, err := repo.Create(ctx, question)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	question.Content = updatedContent
	_, err = repo.Update(ctx, question.ID, question)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	updated, err := repo.GetByID(ctx, question.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}

	if updated.Content != updatedContent {
		t.Errorf("update not persisted")
	}
}

func TestQuestionRepository_Update_NotFound(t *testing.T) {
	repo := setupQuestionRepo(t)
	question := newTestQuestion()
	q, err := repo.Update(t.Context(), uuid.New(), question)

	log.Printf("Returned question: %+v", q)

	log.Printf("Error: %v", err)

	if err == nil {
		t.Fatalf("expected error when updating non-existent question")
	}
}

func TestQuestionRepository_List(t *testing.T) {
	repo := setupQuestionRepo(t)
	ctx := t.Context()

	q1 := newTestQuestion()
	q2 := newTestQuestion()

	_, _ = repo.Create(ctx, q1)
	_, _ = repo.Create(ctx, q2)

	list, err := repo.List(ctx, 10, 1)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}

	if len(list) != 2 {
		t.Errorf("expected 2 rows, got %d", len(list))
	}
}

func TestQuestionRepository_List_Empty(t *testing.T) {
	repo := setupQuestionRepo(t)
	ctx := t.Context()
	list, err := repo.List(ctx, 10, 1)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("expected 0 rows, got %d", len(list))
	}
}

func TestQuestionRepository_Count(t *testing.T) {
	repo := setupQuestionRepo(t)
	ctx := t.Context()

	_, _ = repo.Create(ctx, newTestQuestion())
	_, _ = repo.Create(ctx, newTestQuestion())

	count, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("count failed: %v", err)
	}

	if count != 2 {
		t.Errorf("expected count 2, got %d", count)
	}
}

func TestQuestionRepository_Delete(t *testing.T) {
	repo := setupQuestionRepo(t)
	ctx := t.Context()
	question := newTestQuestion()

	_, err := repo.Create(ctx, question)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	deletedID, err := repo.Delete(ctx, question.ID)
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	if deletedID != question.ID {
		t.Errorf("expected deleted ID %v, got %v", question.ID, deletedID)
	}

	_, err = repo.GetByID(ctx, question.ID)
	if err == nil {
		t.Errorf("expected error when fetching deleted question")
	}
}
