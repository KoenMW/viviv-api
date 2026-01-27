package repository

import (
	"context"

	"go-api/src/domain/model"
)

type ProviderRepository interface {
	BaseRepository[*model.Provider]
	GetByScore(ctx context.Context, score map[string]int, postcode string) ([]*model.Provider, error)
	GetByCategory(ctx context.Context, category string, perPage, page int) ([]*model.Provider, error)
}
