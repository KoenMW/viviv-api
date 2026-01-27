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

func createTestTopicMux(dataPoints int) ([]uuid.UUID, *http.ServeMux) {
	ids, serviceMock := mocks.NewMockTopicService(dataPoints)
	mux := http.NewServeMux()
	authMiddlewareMock := mocks.NewAuthMiddlewareMock()
	rest.RegisterTopicHandler(mux, authMiddlewareMock, serviceMock)

	return ids, mux
}

func TestTopicGetById(t *testing.T) {

	ids, mux := createTestTopicMux(5)

	for _, id := range ids {
		r := httptest.NewRequest(http.MethodGet, "/topics/"+id.String(), nil)
		r.Header.Set("Authorization", "Bearer test1")

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)

		resp := w.Result()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status OK, got %v", resp.Status)
		}
	}
}

func TestTopicGetByIdNotFound(t *testing.T) {

	_, mux := createTestTopicMux(5)
	nonExistentID := uuid.New()

	r := httptest.NewRequest(http.MethodGet, "/topics/"+nonExistentID.String(), nil)
	r.Header.Set("Authorization", "Bearer test1")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}

func TestTopicGetAll(t *testing.T) {

	_, mux := createTestTopicMux(5)

	r := httptest.NewRequest(http.MethodGet, "/topics", nil)
	r.Header.Set("Authorization", "Bearer test1")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestTopicGetAllPagination(t *testing.T) {

	_, mux := createTestTopicMux(25)

	r := httptest.NewRequest(http.MethodGet, "/topics?page=2&page_size=10", nil)
	r.Header.Set("Authorization", "Bearer test1")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestTopicGetAllEmpty(t *testing.T) {

	_, mux := createTestTopicMux(0)

	r := httptest.NewRequest(http.MethodGet, "/topics", nil)
	r.Header.Set("Authorization", "Bearer test1")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestTopicCreate(t *testing.T) {

	_, mux := createTestTopicMux(0)

	body := model.CreateTopicDTO{
		Name:  "Backend",
		Color: "#FF5733",
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("Failed to marshal body: %v", err)
	}

	r := httptest.NewRequest(http.MethodPost, "/topics", bytes.NewReader(bodyBytes))
	r.Header.Set("Authorization", "Bearer test1")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status Created, got %v", resp.Status)
	}
}

func TestTopicCreateInvalidBody(t *testing.T) {

	_, mux := createTestTopicMux(0)

	r := httptest.NewRequest(http.MethodPost, "/topics", nil)
	r.Header.Set("Authorization", "Bearer test1")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status Bad Request, got %v", resp.Status)
	}
}

func TestTopicUpdate(t *testing.T) {

	ids, mux := createTestTopicMux(1)

	for _, id := range ids {
		body := model.TopicDTO{
			ID:    id,
			Name:  "Updated Topic",
			Color: "#00FF00",
		}

		bodyBytes, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("Failed to marshal body: %v", err)
		}

		r := httptest.NewRequest(http.MethodPut, "/topics/"+id.String(), bytes.NewReader(bodyBytes))
		r.Header.Set("Authorization", "Bearer test1")

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)

		resp := w.Result()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status OK, got %v", resp.Status)
		}
	}
}

func TestTopicUpdateNotFound(t *testing.T) {

	_, mux := createTestTopicMux(0)
	nonExistentID := uuid.New()

	body := model.TopicDTO{
		ID:    nonExistentID,
		Name:  "Updated Topic",
		Color: "#00FF00",
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("Failed to marshal body: %v", err)
	}

	r := httptest.NewRequest(http.MethodPut, "/topics/"+nonExistentID.String(), bytes.NewReader(bodyBytes))
	r.Header.Set("Authorization", "Bearer test1")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}

func TestTopicDelete(t *testing.T) {

	ids, mux := createTestTopicMux(1)

	for _, id := range ids {
		r := httptest.NewRequest(http.MethodDelete, "/topics/"+id.String(), nil)
		r.Header.Set("Authorization", "Bearer test1")

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)

		resp := w.Result()
		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status No Content, got %v", resp.Status)
		}
	}
}

func TestTopicDeleteNotFound(t *testing.T) {

	_, mux := createTestTopicMux(0)
	nonExistentID := uuid.New()

	r := httptest.NewRequest(http.MethodDelete, "/topics/"+nonExistentID.String(), nil)
	r.Header.Set("Authorization", "Bearer test1")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}
