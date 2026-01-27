package auth

import (
	"context"
	"net/http"

	"github.com/go-pkgz/auth/token"
)

type AuthMiddleware interface {
	Trace(next http.Handler) http.Handler
	GenerateJWT(w http.ResponseWriter, ctx context.Context, user *token.User, provider string) error
	ResetJWT(w http.ResponseWriter)
	Auth(next http.HandlerFunc) http.HandlerFunc
	SelfOrAdmin(next http.HandlerFunc) http.HandlerFunc
	Admin(next http.HandlerFunc) http.HandlerFunc
}
