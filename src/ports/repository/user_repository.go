package repository

import (
	"context"
	"go-api/src/domain/model"
)

type UserRepository interface {
	BaseRepository[*model.User]
	GetByOAuth(ctx context.Context, oauthID string) (*model.User, error)
}
