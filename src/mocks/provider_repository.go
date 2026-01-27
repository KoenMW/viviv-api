package mocks

import (
	"context"
	"errors"
	"strconv"

	"go-api/src/domain/core"
	"go-api/src/domain/model"
	portRepo "go-api/src/ports/repository"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type MockProviderRepository struct {
	data map[string]*model.Provider
}

func NewMockProviderRepository() ([]uuid.UUID, portRepo.ProviderRepository) {
	data := make(map[string]*model.Provider)
	ids := make([]uuid.UUID, 0, 5)

	for i := range 5 {
		id := uuid.New()
		ids = append(ids, id)
		data[id.String()] = &model.Provider{
			ID:          id,
			Name:        "Name_" + string(rune(i)),
			City:        "city",
			Postcode:    "postcode",
			Street:      "street_name",
			HouseNumber: string(rune(i)),
			Topic:       "topic" + strconv.Itoa((i%2)+1),
			Coords: model.Point{
				X: 1.0,
				Y: 1.0,
			},
		}

	}

	return ids, &MockProviderRepository{data: data}
}

func (r *MockProviderRepository) GetDB(ctx context.Context) (*bun.DB, error) {
	return nil, nil
}

func (r *MockProviderRepository) Create(ctx context.Context, provider *model.Provider) (*model.Provider, error) {
	r.data[provider.ID.String()] = provider
	return provider, nil
}

func (r *MockProviderRepository) List(ctx context.Context, perPage int, page int) ([]*model.Provider, error) {
	providers := make([]*model.Provider, 0, len(r.data))
	index := 0
	start := (page - 1) * perPage
	end := start + perPage

	for _, provider := range r.data {
		if index >= start && index < end {
			providers = append(providers, provider)
		}
		index++
	}

	return providers, nil
}

func (r *MockProviderRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Provider, error) {
	provider, exists := r.data[id.String()]
	if !exists {
		return nil, errors.New(core.ProviderNotFound)
	}

	return provider, nil
}

func (r *MockProviderRepository) GetByScore(ctx context.Context, score map[string]int, coords *model.Point) ([]*model.Provider, error) {
	var providers []*model.Provider

	for i := range 5 {
		providers = append(providers, &model.Provider{
			ID:          uuid.New(),
			City:        "city",
			Postcode:    "postcode",
			Street:      "street_name",
			HouseNumber: "number",
			Topic:       "topic" + strconv.Itoa((i%2)+1),
			Coords: model.Point{
				X: float64(i + 1),
				Y: float64(i + 1),
			},
		})
	}

	return providers, nil
}

func (r *MockProviderRepository) Update(ctx context.Context, id uuid.UUID, provider *model.Provider) (*model.Provider, error) {
	idStr := id.String()
	_, exists := r.data[idStr]
	if !exists {
		return nil, errors.New(core.ProviderNotFound)
	}

	r.data[idStr] = provider

	return provider, nil
}

func (r *MockProviderRepository) GetByTopic(ctx context.Context, topic string, perPage, page int) ([]*model.Provider, error) {
	if topic != "topic" {
		var empty []*model.Provider
		return empty, nil
	}

	providers := make([]*model.Provider, 0, len(r.data))
	index := 0
	start := (page - 1) * perPage
	end := start + perPage

	for _, provider := range r.data {
		if index >= start && index < end {
			providers = append(providers, provider)
		}
		index++
	}

	return providers, nil
}

func (r *MockProviderRepository) Delete(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	_, exists := r.data[id.String()]
	if !exists {
		return uuid.Nil, errors.New(core.ProviderNotFound)
	}

	delete(r.data, id.String())

	return id, nil
}

func (r *MockProviderRepository) Count(ctx context.Context) (int, error) {
	return 5, nil
}
