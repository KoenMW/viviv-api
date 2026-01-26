package auth

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	authPort "go-api/src/ports/auth"

	"github.com/go-pkgz/auth"
	"github.com/go-pkgz/auth/middleware"
	"github.com/go-pkgz/auth/token"
)

type authMiddleware struct {
	authenticator *middleware.Authenticator
}

func setupAuth() *middleware.Authenticator {
	options := auth.Opts{
		SecretReader: token.SecretFunc(func(aud string) (string, error) {
			secret := os.Getenv("JWT_SECRET")
			if secret == "" {
				return "", errors.New("empty JWT_SECRET")
			}
			return secret, nil
		}),
		TokenDuration:  15 * time.Minute,
		CookieDuration: 24 * time.Hour,
		Issuer:         "viviv-api",
		Validator: token.ValidatorFunc(func(_ string, claims token.Claims) bool {
			// allow only dev_* names
			return claims.User != nil && strings.HasPrefix(claims.User.Name, "dev_")
		}),
	}

	service := auth.NewService(options)
	service.AddProvider("github", "<Client ID>", "<Client Secret>")   // add github provider
	service.AddProvider("facebook", "<Client ID>", "<Client Secret>") // add facebook provider

	m := service.Middleware()

	return &m
}

func (a *authMiddleware) SelfOrAdmin(next http.Handler) http.Handler {
	return next
}

func (a *authMiddleware) Admin(next http.Handler) http.Handler {
	return a.authenticator.AdminOnly(next)
}

func NewAuthService() authPort.AuthMiddleware {
	return &authMiddleware{
		authenticator: setupAuth(),
	}
}
