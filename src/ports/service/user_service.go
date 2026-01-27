package service

import (
	"context"
	"go-api/src/domain/model"
	"go-api/src/ports/repository"

	"github.com/go-pkgz/auth/token"
)

type UserService = interface {
	BaseService[*model.User, *model.UserDTO, *model.CreateUserDTO, repository.UserRepository]
	GetOrCreateByOAuthID(ctx context.Context, user *token.User, provider string) (*model.User, error)
}
