package db

import (
	"context"
	"errors"

	"go-api/src/domain/core"
	"go-api/src/domain/model"
	portDB "go-api/src/ports/db"
	"go-api/src/ports/repository"
	portRepo "go-api/src/ports/repository"

	"github.com/uptrace/bun"
)

type ProviderRepository struct {
	repository.BaseRepository[*model.Provider]
}

func NewProviderRepository(db portDB.DB) portRepo.ProviderRepository {
	return &ProviderRepository{
		NewBaseRepository[*model.Provider](db),
	}
}

// GetByScore runs a query that finds providers from categories and in quantities described in the score map.
// Determines distance to provider based on the passed point coordinates.
func (r *ProviderRepository) GetByScore(ctx context.Context, score map[string]int, coordinates *model.Point) ([]*model.Provider, error) {
	var providers []*model.Provider

	db, err := r.GetDB(ctx)
	if err != nil {
		return nil, err
	}

	unionq := createScoreQuery(db, score, coordinates)
	if unionq == nil {
		return nil, errors.New(core.TopicNotFound)
	}

	err = unionq.Scan(ctx, &providers)
	if err != nil {
		return nil, err
	}

	return providers, nil
}

// creates a query using results from each category in the score map.
// Uses SQL's UNION ALL to combine them into single statement.
func createScoreQuery(db *bun.DB, score map[string]int, point *model.Point) *bun.SelectQuery {
	var union *bun.SelectQuery

	for cat, n := range score {
		if n <= 0 {
			continue
		}

		q := db.NewSelect().
			Model((*model.Provider)(nil)).
			Where("category = ?", cat).
			OrderExpr("coords <-> ?", point).
			Limit(n)

		if union == nil {
			union = q
		} else {
			union = union.UnionAll(q)
		}
	}

	return union
}

func (r *ProviderRepository) GetByTopic(ctx context.Context, topic string, perPage, page int) ([]*model.Provider, error) {
	var providers []*model.Provider

	db, err := r.GetDB(ctx)
	if err != nil {
		return nil, err
	}

	err = db.
		NewSelect().
		Model(&providers).
		Where("topic=?", topic).
		Limit(perPage).
		Offset((page - 1) * perPage).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	if len(providers) == 0 {
		return nil, errors.New(core.TopicNotFound)
	}

	return providers, nil
}
