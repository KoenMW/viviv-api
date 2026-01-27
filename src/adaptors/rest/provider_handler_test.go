package rest_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-api/src/adaptors/rest"
	"go-api/src/domain/model"
	"go-api/src/mocks"

	"github.com/google/uuid"
)

func NewTestProviderMux() ([]uuid.UUID, *http.ServeMux) {
	ids, serviceMock := mocks.NewMockProviderService()

	mux := http.NewServeMux()
	authMiddlewareMock := mocks.NewAuthMiddlewareMock()
	rest.RegisterProviderHandler(mux, authMiddlewareMock, serviceMock)

	return ids, mux
}

func TestProviderGetById(t *testing.T) {

	ids, mux := NewTestProviderMux()

	for _, id := range ids {
		r := httptest.NewRequest(http.MethodGet, "/providers"+"/"+id.String(), nil)
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, r)
		resp := w.Result()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status OK, got %v", resp.Status)
		}
	}
}

func TestProviderGetByIdNotFound(t *testing.T) {

	_, mux := NewTestProviderMux()

	nonExistentID := uuid.New()
	r := httptest.NewRequest(http.MethodGet, "/providers"+"/"+nonExistentID.String(), nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}

func TestProviderGetAll(t *testing.T) {

	_, mux := NewTestProviderMux()

	r := httptest.NewRequest(http.MethodGet, "/providers", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestProviderGetAllPagination(t *testing.T) {

	_, mux := NewTestProviderMux()

	r := httptest.NewRequest(http.MethodGet, "/providers?page=2&per_page=10", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestProviderGetAllEmpty(t *testing.T) {

	_, mux := NewTestProviderMux()

	r := httptest.NewRequest(http.MethodGet, "/providers", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestProviderGetByTopic(t *testing.T) {
	_, mux := NewTestProviderMux()

	r := httptest.NewRequest(http.MethodGet, "/providers/topic/topic", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()
	defer resp.Body.Close()

	body := new(bytes.Buffer)
	body.ReadFrom(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
		t.Errorf("Response body: %v", body.String())
	}
}

func TestProviderGetByTopicBadRequest(t *testing.T) {
	_, mux := NewTestProviderMux()

	r := httptest.NewRequest(http.MethodGet, "/providers/topic/empty", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status Bad Request, got %v", resp.Status)
	}
}

func TestProviderGetByScore(t *testing.T) {
	_, mux := NewTestProviderMux()

	scoreBody := model.Result{
		NumOfResults: 5,
		Alpha:        1.5,
		Postcode:     "",
		Scores: []model.Score{
			{
				Topic: "topic1",
				Value: 3.54,
			},
			{
				Topic: "topic2",
				Value: 8.64,
			},
		},
	}

	buf := new(bytes.Buffer)
	json.NewEncoder(buf).Encode(scoreBody)

	r := httptest.NewRequest(http.MethodGet, "/providers/by-score", buf)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", resp.Status)
	}
}

func TestProviderCreate(t *testing.T) {

	_, mux := NewTestProviderMux()

	body := model.ProviderDTO{
		Name:        "name",
		City:        "city",
		Postcode:    "postcode",
		Street:      "street",
		HouseNumber: "house_number",
		Topic:       "topic",
		Coords: model.Point{
			X: 1.0,
			Y: 1.0,
		},
	}

	buf := new(bytes.Buffer)
	json.NewEncoder(buf).Encode(body)

	r := httptest.NewRequest(http.MethodPost, "/providers", buf)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status Created, got %v", resp.Status)
	}
}

func TestProviderCreateInvalidBody(t *testing.T) {

	_, mux := NewTestProviderMux()

	body := model.Question{}

	buf := new(bytes.Buffer)
	json.NewEncoder(buf).Encode(body)

	r := httptest.NewRequest(http.MethodPost, "/providers", buf)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status Bad Request, got %v", resp.Status)
	}
}

func TestProviderCreateEmptyBody(t *testing.T) {

	_, mux := NewTestProviderMux()

	r := httptest.NewRequest(http.MethodPost, "/providers", nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status Bad Request, got %v", resp.Status)
	}
}

func TestProviderUpdate(t *testing.T) {

	ids, mux := NewTestProviderMux()

	for _, id := range ids {
		body := model.ProviderDTO{
			Name:        "new_name",
			City:        "new_city",
			Postcode:    "new_postcode",
			Street:      "new_street",
			HouseNumber: "10B",
			Topic:       "new_topic",
			Coords: model.Point{
				X: 2.0,
				Y: 2.0,
			},
		}

		buf := new(bytes.Buffer)
		json.NewEncoder(buf).Encode(body)

		r := httptest.NewRequest(http.MethodPut, "/providers"+"/"+id.String(), buf)
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, r)
		resp := w.Result()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status OK, got %v", resp.Status)
		}
	}
}

func TestProviderDelete(t *testing.T) {

	ids, mux := NewTestProviderMux()
	for _, id := range ids {
		r := httptest.NewRequest(http.MethodDelete, "/providers"+"/"+id.String(), nil)
		r.Header.Set("Authorization", "Bearer test1")
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, r)
		resp := w.Result()

		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status No Content, got %v", resp.Status)
		}
	}
}

func TestProviderDeleteNotFound(t *testing.T) {
	_, mux := NewTestProviderMux()
	nonExistentID := uuid.New()

	r := httptest.NewRequest(http.MethodDelete, "/providers"+"/"+nonExistentID.String(), nil)
	r.Header.Set("Authorization", "Bearer test1")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, r)
	resp := w.Result()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status Not Found, got %v", resp.Status)
	}
}
