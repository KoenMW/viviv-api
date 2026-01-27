package db

import (
	"context"
	"go-api/src/domain/model"
	dbPort "go-api/src/ports/db"
	"go-api/src/ports/repository"
)

type UserRepository struct {
	repository.BaseRepository[*model.User]
}

func (r *UserRepository) GetByOAuth(ctx context.Context, oauthID string) (*model.User, error) {
	db, err := r.GetDB(ctx)
	if err != nil {
		return nil, err
	}

	var user model.User
	err = db.NewSelect().
		Model(&user).
		Where("oauth_id = ?", oauthID).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func NewUserRepository(db dbPort.DB) repository.UserRepository {
	return &UserRepository{BaseRepository: NewBaseRepository[*model.User](db)}
}
