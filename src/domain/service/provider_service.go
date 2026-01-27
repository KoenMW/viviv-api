package service

import (
	"context"
	"strings"

	"go-api/src/domain/model"
	portRepo "go-api/src/ports/repository"
	portService "go-api/src/ports/service"
)

type ProviderService struct {
	*BaseService[*model.Provider, *model.ProviderDTO, *model.CreateProviderDTO, portRepo.ProviderRepository]
}

func NewProviderService(repo portRepo.ProviderRepository) portService.ProviderService {
	return &ProviderService{
		BaseService: &BaseService[*model.Provider, *model.ProviderDTO, *model.CreateProviderDTO, portRepo.ProviderRepository]{
			repo: repo,
		},
	}
}

func (s *ProviderService) GetByScore(ctx context.Context, result *model.Result) ([]*model.ProviderDTO, error) {
	var zero []*model.ProviderDTO

	if err := result.Validate(); err != nil {
		return zero, err
	}

	amounts := result.CalculateQueryAmount()

	providers, err := s.repo.GetByScore(ctx, amounts, &result.Coordinates)
	if err != nil {
		return nil, err
	}

	var providersList []*model.ProviderDTO
	for _, provider := range providers {
		providersList = append(providersList, &model.ProviderDTO{
			ID:          provider.ID,
			Name:        provider.Name,
			City:        provider.City,
			Postcode:    provider.Postcode,
			Street:      provider.Street,
			HouseNumber: provider.HouseNumber,
			Topic:       provider.Topic,
			Coords:      provider.Coords,
		})
	}

	return providersList, nil
}

func (s *ProviderService) GetByTopic(ctx context.Context, topic string, perPage, page int) ([]*model.ProviderDTO, error) {
	topic = strings.ReplaceAll(topic, "_", " ")

	providers, err := s.repo.GetByTopic(ctx, topic, perPage, page)
	if err != nil {
		return nil, err
	}

	var providersList []*model.ProviderDTO
	for _, provider := range providers {
		providersList = append(providersList, &model.ProviderDTO{
			ID:          provider.ID,
			Name:        provider.Name,
			City:        provider.City,
			Postcode:    provider.Postcode,
			Street:      provider.Street,
			HouseNumber: provider.HouseNumber,
			Topic:       provider.Topic,
			Coords:      provider.Coords,
		})
	}

	return providersList, nil
}
