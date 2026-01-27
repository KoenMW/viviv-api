package service_test

import (
	"context"
	"testing"

	"go-api/src/domain/core"
	"go-api/src/domain/model"
	"go-api/src/domain/service"
	"go-api/src/mocks"
	portService "go-api/src/ports/service"

	"github.com/google/uuid"
)

func NewTestProviderService() ([]uuid.UUID, portService.ProviderService) {
	ids, repo := mocks.NewMockProviderRepository()
	testService := service.NewProviderService(repo)

	return ids, testService
}

func TestProviderGetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ids, service := NewTestProviderService()

	for i, id := range ids {
		provider, err := service.GetByID(ctx, id)
		if err != nil {
			t.Errorf("Encountered an error: %v", err)
		}

		expectName := "Name_" + string(rune(i))
		if provider.Name != expectName {
			t.Errorf("provider.Name value is not correct: %v. Expected %v", provider.Name, expectName)
		}

		if provider.City != "city" {
			t.Errorf("provider.City is not correct: %v. Expected city", provider.City)
		}

		if provider.Postcode != "postcode" {
			t.Errorf("provider.Postcode is not correct: %v. Expected postcode", provider.Postcode)
		}

		if provider.Street != "street_name" {
			t.Errorf("provider.Street value is not correct: %v. Expected %v", provider.Street, "street_name")
		}

		if provider.HouseNumber != string(rune(i)) {
			t.Errorf("provider.HouseNumber value is not correct: %v. Expected %v", provider.HouseNumber, i)
		}

		if provider.Topic != "topic1" && provider.Topic != "topic2" {
			t.Errorf("provider.Topic value is not correct: %v. Expected %v", provider.Topic, "topic")
		}

		expectCoord := 1.0
		if provider.Coords.X != expectCoord {
			t.Errorf("Coords.X value is not what was expected: %v != %v", provider.Coords.X, expectCoord)
		}

		if provider.Coords.Y != expectCoord {
			t.Errorf("Coords.Y value is not what was expected: %v != %v", provider.Coords.X, expectCoord)
		}
	}
}

func TestProviderGetByIDNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, service := NewTestProviderService()

	newID := uuid.New()
	_, err := service.GetByID(ctx, newID)

	if err.Error() != core.ProviderNotFound {
		t.Errorf("Error mismatch: %v != %v", err, core.ProviderNotFound)
	}
}

func TestProviderGetAllPagination(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, service := NewTestProviderService()

	perPage := 5

	for page := range 2 {
		providers, err := service.List(ctx, perPage, page+1)
		if err != nil {
			t.Errorf("Did not expect error after List, got: %v", err)
		}

		count := len(providers)

		if page == 0 && count != 5 {
			t.Errorf("Unexpected number of entities returned: %v. Expected 5", count)
		} else if page == 1 && count != 0 {
			t.Errorf("Unexpected number of entities returned: %v. Expected 0", count)
		}

		for _, provider := range providers {
			if provider.City != "city" {
				t.Errorf("Wrong value for City: %v. Expected city", provider.City)
			}

			if provider.Postcode != "postcode" {
				t.Errorf("Wrong value for Postcode: %v. Expected postcode", provider.Postcode)
			}

			if provider.Street != "street_name" {
				t.Errorf("Wrong value for Street: %v. Expected street_name", provider.Street)
			}

			if provider.Topic != "topic1" && provider.Topic != "topic2" {
				t.Errorf("Wrong value for Topic: %v. Expected topic", provider.Topic)
			}

			if provider.Coords.X != 1.0 {
				t.Errorf("Wrong value for Coords.X: %v. Expected 1.0", provider.Coords.X)
			}

			if provider.Coords.Y != 1.0 {
				t.Errorf("Wrong value for Coords.Y: %v. Expected 1.0", provider.Coords.Y)
			}
		}
	}
}

func TestProviderGetByTopic(t *testing.T) {
	ctx := context.Background()
	_, service := NewTestProviderService()

	perPage := 5

	for page := range 2 {
		providers, err := service.GetByTopic(ctx, "topic", perPage, page+1)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		count := len(providers)

		if page == 0 && count != 5 {
			t.Errorf("Unexpected number of entities returned: %v. Expected 5", count)
		} else if page == 1 && count != 0 {
			t.Errorf("Unexpected number of entities returned: %v. Expected 0", count)
		}

		for _, provider := range providers {
			if provider.City != "city" {
				t.Errorf("Wrong value for City: %v. Expected city", provider.City)
			}

			if provider.Postcode != "postcode" {
				t.Errorf("Wrong value for Postcode: %v. Expected postcode", provider.Postcode)
			}

			if provider.Street != "street_name" {
				t.Errorf("Wrong value for Street: %v. Expected street_name", provider.Street)
			}

			if provider.Topic != "topic1" && provider.Topic != "topic2" {
				t.Errorf("Wrong value for Topic: %v. Expected topic", provider.Topic)
			}

			if provider.Coords.X != 1.0 {
				t.Errorf("Wrong value for Coords.X: %v. Expected 1.0", provider.Coords.X)
			}

			if provider.Coords.Y != 1.0 {
				t.Errorf("Wrong value for Coords.Y: %v. Expected 1.0", provider.Coords.Y)
			}
		}
	}
}

func TestProviderGetByScore(t *testing.T) {
	ctx := context.Background()

	_, service := NewTestProviderService()

	body := &model.Result{
		NumOfResults: 5,
		Alpha:        1.5,
		Postcode:     "1111AA",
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

	providers, err := service.GetByScore(ctx, body)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	for i, provider := range providers {
		if provider.City != "city" {
			t.Errorf("Wrong value for City: %v. Expected city", provider.City)
		}

		if provider.Postcode != "postcode" {
			t.Errorf("Wrong value for Postcode: %v. Expected postcode", provider.Postcode)
		}

		if provider.Street != "street_name" {
			t.Errorf("Wrong value for Street: %v. Expected street_name", provider.Street)
		}

		if provider.Topic != "topic1" && provider.Topic != "topic2" {
			t.Errorf("Wrong value for Topic: %v. Expected topic1 or topic2", provider.Topic)
		}

		coordValue := float64(i + 1)

		if provider.Coords.X != coordValue {
			t.Errorf("Wrong value for Coords.X: %v. Expected %v", provider.Coords.X, coordValue)
		}

		if provider.Coords.Y != coordValue {
			t.Errorf("Wrong value for Coords.Y: %v. Expected %v", provider.Coords.Y, coordValue)
		}
	}
}

func TestProviderCreate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, service := NewTestProviderService()

	body := &model.CreateProviderDTO{
		Name:        "new_name",
		City:        "new_city",
		Postcode:    "new_postcode",
		Street:      "new_street",
		HouseNumber: "new_number",
		Topic:       "new_topic",
		Coords: model.Point{
			X: 4.0,
			Y: 4.0,
		},
	}

	dto, err := service.Create(ctx, body)
	if err != nil {
		t.Errorf("Unexpected error after create: %v", err)
	}

	if dto.Name != "new_name" {
		t.Errorf("Wrong value for Name: %v. Expected new_name", dto.Name)
	}

	if dto.City != "new_city" {
		t.Errorf("Wrong value for City: %v. Expected new_city", dto.City)
	}

	if dto.Postcode != "new_postcode" {
		t.Errorf("Wrong value for Postcode: %v. Expected new_postcode", dto.Postcode)
	}

	if dto.Street != "new_street" {
		t.Errorf("Wrong value for Street: %v. Expected new_street", dto.Street)
	}

	if dto.HouseNumber != "new_number" {
		t.Errorf("Wrong value for HouseNumber: %v. Expected new_number", dto.HouseNumber)
	}

	if dto.Topic != "new_topic" {
		t.Errorf("Wrong value for Topic: %v. Expected new_topic", dto.Topic)
	}

	if dto.Coords.X != 4.0 {
		t.Errorf("Wrong value for Coords.X: %v. Expected 4.0", dto.Coords.X)
	}

	if dto.Coords.Y != 4.0 {
		t.Errorf("Wrong value for Coords.Y: %v. Expected 4.0", dto.Coords.Y)
	}
}

func TestProviderCreateInvalidBody(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, service := NewTestProviderService()

	body := &model.CreateProviderDTO{}

	_, err := service.Create(ctx, body)
	if err == nil {
		t.Errorf("Expected error, found nil")
	}
}

func TestProviderUpdate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ids, service := NewTestProviderService()

	updateID := ids[0]

	updateBody := &model.ProviderDTO{
		ID:          updateID,
		Name:        "updated_name",
		City:        "updated_city",
		Postcode:    "updated_postcode",
		Street:      "updated_street",
		HouseNumber: "updated_number",
		Topic:       "updated_topic",
		Coords: model.Point{
			X: 99.99,
			Y: 99.99,
		},
	}

	provider, err := service.Update(ctx, updateID, updateBody)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if provider.Name != "updated_name" {
		t.Errorf("Wrong value for Name: %v. Expected updated_name", provider.Name)
	}

	if provider.City != "updated_city" {
		t.Errorf("Wrong value for City: %v. Expected updated_city", provider.City)
	}

	if provider.Postcode != "updated_postcode" {
		t.Errorf("Wrong value for Postcode: %v. Expected updated_postcode", provider.Postcode)
	}

	if provider.Street != "updated_street" {
		t.Errorf("Wrong value for Street: %v. Expected updated_street", provider.Street)
	}

	if provider.HouseNumber != "updated_number" {
		t.Errorf("Wrong value for HouseNumber: %v. Expected updated_number", provider.HouseNumber)
	}

	if provider.Topic != "updated_topic" {
		t.Errorf("Wrong value for Topic: %v. Expected updated_topic", provider.Topic)
	}

	if provider.Coords.X != 99.99 {
		t.Errorf("Wrong value for Coords.X: %v. Expected 4.0", provider.Coords.X)
	}

	if provider.Coords.Y != 99.99 {
		t.Errorf("Wrong value for Coords.Y: %v. Expected 4.0", provider.Coords.Y)
	}
}

func TestProviderDelete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ids, service := NewTestProviderService()

	deleteID := ids[0]

	id, err := service.Delete(ctx, deleteID)
	if err != nil {
		t.Errorf("Unexpected error while deleting: %v", err)
	}

	if id != deleteID {
		t.Errorf("Unexpected value for deleted id: %v, expected %v", id, deleteID)
	}
}

func TestProviderDeleteNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, service := NewTestProviderService()

	deleteID := uuid.New()

	_, err := service.Delete(ctx, deleteID)
	if err == nil {
		t.Errorf("Expected error when deleting non-existent ID, got nil")
	}
}
