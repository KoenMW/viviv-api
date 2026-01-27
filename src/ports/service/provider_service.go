package service

import (
	"context"

	"go-api/src/domain/model"
	"go-api/src/ports/repository"
)

type ProviderService interface {
	BaseService[*model.Provider, *model.ProviderDTO, *model.CreateProviderDTO, repository.ProviderRepository]
	GetByScore(ctx context.Context, score *model.Result) ([]*model.ProviderDTO, error)
	GetByTopic(ctx context.Context, topic string, perPage, page int) ([]*model.ProviderDTO, error)
}
