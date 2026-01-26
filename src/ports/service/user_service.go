package service

import (
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
)

type UserService = interface {
	BaseService[*model.User, *model.UserDTO, *model.CreateUserDTO, repository.UserRepository]
}
