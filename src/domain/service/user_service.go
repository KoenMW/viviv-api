package service

import (
	"context"
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
	"go-api/src/ports/service"
)

type UserService struct {
	*BaseService[*model.User, *model.UserDTO, *model.CreateUserDTO, repository.UserRepository]
}

func (s *UserService) GetByOAuth(ctx context.Context, oauthID string) (*model.User, error) {
	return s.repo.GetByOAuth(ctx, oauthID)
}

func NewUserService(repo repository.UserRepository) service.UserService {
	return &UserService{
		BaseService: NewBaseService[*model.User, *model.UserDTO, *model.CreateUserDTO](repo),
	}
}
