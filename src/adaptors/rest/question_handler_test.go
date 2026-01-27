package rest_test

import (
	"bytes"
	"encoding/json"
	"go-api/src/adaptors/rest"
	"go-api/src/domain/model"
	"go-api/src/mocks"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func createTestQuestionMux(dataPoints int) ([]uuid.UUID, *http.ServeMux) {
	ids, serviceMock := mocks.NewMockQuestionService(dataPoints)
	mux := http.NewServeMux()
	authMiddlewareMock := mocks.NewAuthMiddlewareMock()
	rest.RegisterQuestionHandler(mux, authMiddlewareMock, serviceMock)

	return ids, mux
}

func TestQuestionGetById(t *testing.T) {
	ids, mux := createTestQuestionMux(5)

	for _, id := range ids {
		r := httptest.NewRequest(http.MethodGet, "/questions"+"/"+id.String(), nil)
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		resp := w.Result()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status OK, got %v", resp.Status)
		}
	}
}

func TestQuestionGetByIdNotFound(t *testing.T) {
	_, mux := createTestQuestionMux(5)
	nonExistentID := uuid.New()
	r := httptest.NewRequest(http.MethodGet, "/questions"+"/"+nonExistentID.String(), nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	resp := w.Result()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}

func TestQuestionGetAll(t *testing.T) {
	_, mux := createTestQuestionMux(5)
	r := httptest.NewRequest(http.MethodGet, "/questions", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestQuestionGetAllPagination(t *testing.T) {
	_, mux := createTestQuestionMux(25)

	r := httptest.NewRequest(http.MethodGet, "/questions?page=2&page_size=10", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestQuestionGetAllEmpty(t *testing.T) {
	_, mux := createTestQuestionMux(0)
	r := httptest.NewRequest(http.MethodGet, "/questions", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestQuestionCreate(t *testing.T) {
	_, mux := createTestQuestionMux(0)

	body := model.CreateQuestionDTO{
		TopicID:         uuid.New(),
		QuestionnaireID: uuid.New(),
		Content:         "content",
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("Failed to marshal body: %v", err)
	}

	r := httptest.NewRequest(http.MethodPost, "/questions", bytes.NewReader(bodyBytes))
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	resp := w.Result()
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status Created, got %v", resp.Status)
	}
}

func TestQuestionCreateInvalidBody(t *testing.T) {
	_, mux := createTestQuestionMux(0)

	r := httptest.NewRequest(http.MethodPost, "/questions", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status Bad Request, got %v", resp.Status)
	}
}

func TestQuestionCreateEmptyBody(t *testing.T) {
	_, mux := createTestQuestionMux(0)
	r := httptest.NewRequest(http.MethodPost, "/questions", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status Bad Request, got %v", resp.Status)
	}
}

func TestQuestionUpdate(t *testing.T) {
	ids, mux := createTestQuestionMux(1)
	for _, id := range ids {
		body := model.QuestionDTO{
			ID:              id,
			TopicID:         uuid.New(),
			QuestionnaireID: uuid.New(),
			Content:         "updated content",
		}

		bodyBytes, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("Failed to marshal body: %v", err)
		}

		r := httptest.NewRequest(http.MethodPut, "/questions"+"/"+id.String(), bytes.NewReader(bodyBytes))
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, r)
		resp := w.Result()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status OK, got %v", resp.Status)
		}
	}
}

func TestQuestionUpdateNotFound(t *testing.T) {
	_, mux := createTestQuestionMux(0)
	nonExistentID := uuid.New()

	body := model.QuestionDTO{
		ID:              nonExistentID,
		TopicID:         uuid.New(),
		QuestionnaireID: uuid.New(),
		Content:         "updated content",
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("Failed to marshal body: %v", err)
	}

	r := httptest.NewRequest(http.MethodPut, "/questions"+"/"+nonExistentID.String(), bytes.NewReader(bodyBytes))
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	resp := w.Result()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}

func TestQuestionUpdateInvalidBody(t *testing.T) {
	ids, mux := createTestQuestionMux(1)

	body := &map[string]any{
		"text":    12345,
		"type":    "multiple_choice",
		"options": "not-an-array",
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("Failed to marshal body: %v", err)
	}

	for _, id := range ids {
		r := httptest.NewRequest(http.MethodPut, "/questions"+"/"+id.String(), bytes.NewReader(bodyBytes))
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		resp := w.Result()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("Expected status Bad Request, got %v", resp.Status)
		}
	}
}

func TestQuestionDelete(t *testing.T) {
	ids, mux := createTestQuestionMux(1)

	for _, id := range ids {
		r := httptest.NewRequest(http.MethodDelete, "/questions"+"/"+id.String(), nil)
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		resp := w.Result()
		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status No Content, got %v", resp.Status)
		}
	}
}

func TestQuestionDeleteNotFound(t *testing.T) {
	_, mux := createTestQuestionMux(0)
	nonExistentID := uuid.New()
	r := httptest.NewRequest(http.MethodDelete, "/questions"+"/"+nonExistentID.String(), nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	resp := w.Result()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}
