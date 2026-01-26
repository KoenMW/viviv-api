package service

import (
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
	"go-api/src/ports/service"
)

type UserService struct {
	service.BaseService[*model.User, *model.UserDTO, *model.CreateUserDTO, repository.UserRepository]
}

func NewUserService(repo repository.UserRepository) service.UserService {
	return &UserService{
		BaseService: NewBaseService[*model.User, *model.UserDTO, *model.CreateUserDTO](repo),
	}
}
