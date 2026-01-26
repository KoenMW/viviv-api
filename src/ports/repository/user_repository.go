package repository

import (
	"go-api/src/domain/model"
)

type UserRepository interface {
	BaseRepository[*model.User]
}
