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

func createTestQuestionnaireMux(dataPoints int) ([]uuid.UUID, *http.ServeMux) {
	ids, serviceMock := mocks.NewMockQuestionnaireService(dataPoints)

	mux := http.NewServeMux()
	authMiddlewareMock := mocks.NewAuthMiddlewareMock()
	rest.RegisterQuestionnaireHandler(mux, authMiddlewareMock, serviceMock)

	return ids, mux
}

func TestQuestionnaireGetById(t *testing.T) {
	ids, mux := createTestQuestionnaireMux(5)

	for _, id := range ids {
		r := httptest.NewRequest(http.MethodGet, "/questionnaires"+"/"+id.String(), nil)
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, r)
		resp := w.Result()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status OK, got %v", resp.Status)
		}
	}
}

func TestQuestionnaireGetByIdNotFound(t *testing.T) {
	_, mux := createTestQuestionnaireMux(5)

	nonExistentID := uuid.New()
	r := httptest.NewRequest(http.MethodGet, "/questionnaires"+"/"+nonExistentID.String(), nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}

func TestQuestionnaireGetAll(t *testing.T) {
	_, mux := createTestQuestionnaireMux(5)

	r := httptest.NewRequest(http.MethodGet, "/questionnaires", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestQuestionnaireGetAllPagination(t *testing.T) {
	_, mux := createTestQuestionnaireMux(25)

	r := httptest.NewRequest(http.MethodGet, "/questionnaires?page=2&per_page=10", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestQuestionnaireGetAllEmpty(t *testing.T) {
	_, mux := createTestQuestionnaireMux(0)

	r := httptest.NewRequest(http.MethodGet, "/questionnaires", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestQuestionnaireCreateQuestionnaire(t *testing.T) {
	_, mux := createTestQuestionnaireMux(0)

	body := model.CreateQuestionnaireDTO{
		Title: "New Questionnaire",
		Color: "Red",
	}

	buf := new(bytes.Buffer)
	json.NewEncoder(buf).Encode(body)

	r := httptest.NewRequest(http.MethodPost, "/questionnaires", buf)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status Created, got %v", resp.Status)
	}
}

func TestQuestionnaireCreateQuestionnaireInvalidBody(t *testing.T) {
	_, mux := createTestQuestionnaireMux(0)

	body := model.CreateQuestionnaireDTO{
		Title: "New Questionnaire",
	}

	buf := new(bytes.Buffer)
	json.NewEncoder(buf).Encode(body)

	r := httptest.NewRequest(http.MethodPost, "/questionnaires", buf)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status Bad Request, got %v", resp.Status)
	}
}

func TestQuestionnaireCreateQuestionnaireEmptyBody(t *testing.T) {
	_, mux := createTestQuestionnaireMux(0)

	r := httptest.NewRequest(http.MethodPost, "/questionnaires", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status Bad Request, got %v", resp.Status)
	}
}

func TestQuestionnaireUpdateQuestionnaire(t *testing.T) {
	ids, mux := createTestQuestionnaireMux(1)

	for _, id := range ids {
		body := model.CreateQuestionnaireDTO{
			Title: "Updated Questionnaire",
			Color: "Blue",
		}

		buf := new(bytes.Buffer)
		json.NewEncoder(buf).Encode(body)

		r := httptest.NewRequest(http.MethodPut, "/questionnaires"+"/"+id.String(), buf)
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, r)
		resp := w.Result()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status OK, got %v", resp.Status)
		}
	}
}

func TestQuestionnaireDeleteQuestionnaire(t *testing.T) {
	ids, mux := createTestQuestionnaireMux(1)
	for _, id := range ids {
		r := httptest.NewRequest(http.MethodDelete, "/questionnaires"+"/"+id.String(), nil)
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, r)
		resp := w.Result()

		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status No Content, got %v", resp.Status)
		}
	}
}

func TestQuestionnaireDeleteNotFound(t *testing.T) {
	_, mux := createTestQuestionnaireMux(0)
	nonExistentID := uuid.New()

	r := httptest.NewRequest(http.MethodDelete, "/questionnaires"+"/"+nonExistentID.String(), nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}
