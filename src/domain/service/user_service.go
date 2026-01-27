package service

import (
	"context"
	"fmt"
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
	"go-api/src/ports/service"
	"time"

	"github.com/go-pkgz/auth/token"
	"github.com/google/uuid"
)

type UserService struct {
	*BaseService[*model.User, *model.UserDTO, *model.CreateUserDTO, repository.UserRepository]
}

func (s *UserService) GetByOAuth(ctx context.Context, oauthID string) (*model.User, error) {
	return s.repo.GetByOAuth(ctx, oauthID)
}

func (s *UserService) GetOrCreateByOAuthID(ctx context.Context, pUser *token.User, provider string) (*model.User, error) {
	pUser.ID = fmt.Sprintf("%s_%s", provider, pUser.ID)
	user, err := s.repo.GetByOAuth(ctx, pUser.ID)
	if user != nil && err == nil {
		return user, nil
	}

	now := time.Now().UTC()

	newUser := model.User{
		ID:        uuid.New(),
		Name:      pUser.Name,
		Email:     pUser.Email,
		OauthID:   pUser.ID,
		IsAdmin:   false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err = s.repo.Create(ctx, &newUser)
	if err != nil {
		return nil, err
	}
	return &newUser, nil
}

func NewUserService(repo repository.UserRepository) service.UserService {
	return &UserService{
		BaseService: &BaseService[*model.User, *model.UserDTO, *model.CreateUserDTO, repository.UserRepository]{repo: repo},
	}
}
