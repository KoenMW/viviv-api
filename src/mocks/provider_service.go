package mocks

import (
	"context"
	"errors"

	"go-api/src/domain/core"
	"go-api/src/domain/model"
	portService "go-api/src/ports/service"

	"github.com/google/uuid"
)

type MockProviderService struct {
	data map[string]*model.Provider
}

func NewMockProviderService() ([]uuid.UUID, portService.ProviderService) {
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
			Topic:       "topic",
			Coords: model.Point{
				X: 5.31,
				Y: 10.23,
			},
		}
	}

	return ids, &MockProviderService{data: data}
}

func (s *MockProviderService) Create(ctx context.Context, dto *model.CreateProviderDTO) (*model.ProviderDTO, error) {
	if dto.Validate() != nil {
		return nil, errors.New("invalid data in DTO")
	}

	newID := uuid.New()
	provider := &model.Provider{
		ID:       newID,
		Name:     dto.Name,
		City:     dto.City,
		Postcode: dto.Postcode,
		Street:   dto.Street,
		Topic:    dto.Topic,
		Coords:   dto.Coords,
	}

	s.data[newID.String()] = provider

	dtoResult := &model.ProviderDTO{}
	dtoResult.ReceiveEntity(provider)

	return dtoResult, nil
}

func (s *MockProviderService) List(ctx context.Context, perPage int, page int) ([]*model.ProviderDTO, error) {
	providers := make([]*model.ProviderDTO, 0, len(s.data))

	index := 0
	start := (page - 1) * perPage
	end := start + perPage

	for _, provider := range s.data {
		if index >= start && index < end {
			dto := &model.ProviderDTO{}
			dto.ReceiveEntity(provider)
			providers = append(providers, dto)
		}
		index++
	}

	return providers, nil
}

func (s *MockProviderService) GetByID(ctx context.Context, id uuid.UUID) (*model.ProviderDTO, error) {
	provider, exists := s.data[id.String()]
	if !exists {
		return nil, errors.New(core.ProviderNotFound)
	}

	dto := &model.ProviderDTO{}
	dto.ReceiveEntity(provider)

	return dto, nil
}

func (s *MockProviderService) GetByScore(ctx context.Context, score *model.Result) ([]*model.ProviderDTO, error) {
	providers := make([]*model.ProviderDTO, 5)

	return providers, nil
}

func (s *MockProviderService) GetByTopic(ctx context.Context, topic string, perPage, page int) ([]*model.ProviderDTO, error) {
	if topic != "topic" {
		return nil, errors.New(core.TopicNotFound)
	}
	providers := make([]*model.ProviderDTO, 0, len(s.data))

	index := 0
	start := (page - 1) * perPage
	end := start + perPage

	for _, provider := range s.data {
		if index >= start && index < end {
			dto := &model.ProviderDTO{}
			dto.ReceiveEntity(provider)
			providers = append(providers, dto)
		}
		index++
	}

	return providers, nil
}

func (s *MockProviderService) Update(ctx context.Context, id uuid.UUID, provider *model.ProviderDTO) (*model.ProviderDTO, error) {
	_, exists := s.data[id.String()]
	if !exists {
		return nil, errors.New(core.ProviderNotFound)
	}

	newProvider := &model.Provider{
		ID:          id,
		Name:        provider.Name,
		City:        provider.City,
		Postcode:    provider.Postcode,
		Street:      provider.Street,
		HouseNumber: provider.HouseNumber,
		Topic:       provider.Topic,
		Coords:      provider.Coords,
	}

	s.data[id.String()] = newProvider

	dto := &model.ProviderDTO{}
	dto.ReceiveEntity(newProvider)

	return dto, nil
}

func (s *MockProviderService) Delete(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	_, exists := s.data[id.String()]
	if !exists {
		return uuid.Nil, errors.New(core.ProviderNotFound)
	}

	delete(s.data, id.String())

	return id, nil
}

func (s *MockProviderService) Count(ctx context.Context) (int, error) {
	return 5, nil
}
