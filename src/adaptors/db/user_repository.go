package db

import (
	"go-api/src/domain/model"
	dbPort "go-api/src/ports/db"
	"go-api/src/ports/repository"
)

type UserRepository struct {
	repository.BaseRepository[*model.User]
}

func NewUserRepository(db dbPort.DB) repository.UserRepository {

	return &UserRepository{BaseRepository: NewRepository[*model.User](db)}
}
