package repository

import (
	"context"

	"go-api/src/domain/model"
)

type ProviderRepository interface {
	BaseRepository[*model.Provider]
	GetByScore(ctx context.Context, score map[string]int, coordinates *model.Point) ([]*model.Provider, error)
	GetByTopic(ctx context.Context, topic string, perPage, page int) ([]*model.Provider, error)
}
