package rest

import (
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
	"go-api/src/ports/service"
	"net/http"
)

type UserHandler struct {
	Basehandler[*model.User, *model.UserDTO, *model.CreateUserDTO, repository.UserRepository, service.UserService]
	UserService service.UserService
}

func RegisterUserHandler(mux *http.ServeMux, s service.UserService) {
	handler := &UserHandler{
		UserService: s,
	}

	RegisterCRUD(mux, "/users", handler)
}
