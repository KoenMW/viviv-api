package rest

import (
	"fmt"
	"go-api/src/domain/model"
	authMiddleware "go-api/src/ports/auth"
	"go-api/src/ports/repository"
	"go-api/src/ports/service"
	"log"
	"net/http"

	"github.com/go-pkgz/auth/token"
)

type UserHandler struct {
	Basehandler[*model.User, *model.UserDTO, *model.CreateUserDTO, repository.UserRepository, service.UserService]
	UserService service.UserService
}

func (h *UserHandler) hello(w http.ResponseWriter, r *http.Request) {
	log.Println("Hello handler called")
	user, err := token.GetUserInfo(r)
	if err != nil {
		WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
			"message": "couldn't get user info",
			"error":   err.Error(),
		})
		return
	}

	log.Printf("Hello handler accessed by user: %v", user)

	WriteJSONResponse(w, http.StatusOK, &map[string]string{
		"message": fmt.Sprintf("Hello %v", user.Name),
	})
}

func RegisterUserHandler(mux *http.ServeMux, auth authMiddleware.AuthMiddleware, s service.UserService) {
	handler := &UserHandler{
		UserService: s,
	}

	RegisterCRUD(mux, "/users", handler)
	mux.HandleFunc("GET /hello", auth.Auth(handler.hello))
}
