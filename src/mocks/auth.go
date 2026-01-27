package mocks

import (
	"context"
	"go-api/src/ports/auth"
	"net/http"

	"github.com/go-pkgz/auth/token"
)

type AuthMiddlewareMock struct{}

func NewAuthMiddlewareMock() auth.AuthMiddleware {
	return &AuthMiddlewareMock{}
}

func (a *AuthMiddlewareMock) Trace(next http.Handler) http.Handler {
	return next
}

func (a *AuthMiddlewareMock) GenerateJWT(w http.ResponseWriter, ctx context.Context, user *token.User, provider string) error {
	return nil
}

func (a *AuthMiddlewareMock) ResetJWT(w http.ResponseWriter) {}

func (a *AuthMiddlewareMock) Auth(next http.HandlerFunc) http.HandlerFunc {
	return next
}

func (a *AuthMiddlewareMock) SelfOrAdmin(next http.HandlerFunc) http.HandlerFunc {
	return next
}

func (a *AuthMiddlewareMock) Admin(next http.HandlerFunc) http.HandlerFunc {
	return next
}
