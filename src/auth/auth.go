package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"go-api/src/adaptors/rest"
	authPort "go-api/src/ports/auth"
	"go-api/src/ports/service"

	"github.com/go-pkgz/auth"
	"github.com/go-pkgz/auth/middleware"
	"github.com/go-pkgz/auth/token"
)

type authMiddleware struct {
	service      *auth.Service
	middleware   *middleware.Authenticator
	tokenservice *token.Service
}

func NewAuthMiddleware(userService service.UserService) authPort.AuthMiddleware {
	options := auth.Opts{
		SecretReader: token.SecretFunc(func(aud string) (string, error) {
			secret := os.Getenv("JWT_SECRET")
			if secret == "" {
				return "", errors.New("empty JWT_SECRET")
			}
			return secret, nil
		}),
		ClaimsUpd: token.ClaimsUpdFunc(func(claims token.Claims) token.Claims {
			// ! if this is empty than I should add it to the database or stop login
			dbUser, err := userService.GetByOAuth(context.Background(), claims.User.ID)
			if err == nil {
				log.Printf("User with OAuth ID %s not found: %v", claims.User.ID, err)
				claims.User.SetAdmin(dbUser.IsAdmin)
			}
			return claims
		}),
		TokenDuration:  15 * time.Minute,
		CookieDuration: 24 * time.Hour,
		Issuer:         "viviv-api",
	}

	service := auth.NewService(options)
	service.AddProvider("google", os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"))

	m := service.Middleware()

	return &authMiddleware{
		service:      service,
		middleware:   &m,
		tokenservice: service.TokenService(),
	}
}

func (a *authMiddleware) Trace(next http.Handler) http.Handler {
	return a.middleware.Trace(next)
}

func (a *authMiddleware) GenerateJWT(w http.ResponseWriter, user *token.User, provider string) error {
	user.ID = fmt.Sprintf("%s_%s", provider, user.ID)
	claims := token.Claims{
		User: user,
	}

	_, err := a.tokenservice.Set(w, claims)
	return err
}

func (a *authMiddleware) ResetJWT(w http.ResponseWriter) {
	a.tokenservice.Reset(w)
}

func (a *authMiddleware) Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, err := token.GetUserInfo(r)
		if err != nil {
			rest.WriteJSONResponse(w, http.StatusForbidden, &map[string]string{
				"message": "forbidden",
				"error":   err.Error(),
			})
			return
		}
		next(w, r)
	}
}

func (a *authMiddleware) SelfOrAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := token.GetUserInfo(r)
		if err != nil {
			rest.WriteJSONResponse(w, http.StatusForbidden, &map[string]string{
				"message": "forbidden",
				"error":   err.Error(),
			})
			return
		}
		id, err := rest.ParsePathID(r)
		if err != nil {
			rest.WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
				"message": "bad request",
				"error":   err.Error(),
			})
			return
		}

		fmt.Println("User ID:", user.ID, "Path ID:", id)

		if user.ID != id.String() && !user.IsAdmin() {
			rest.WriteJSONResponse(w, http.StatusForbidden, &map[string]string{
				"message": "forbidden",
				"error":   "user is not authorized",
			})
			return
		}
		next(w, r)
	}
}

func (a *authMiddleware) Admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := token.GetUserInfo(r)
		if err != nil || !user.IsAdmin() {
			rest.WriteJSONResponse(w, http.StatusForbidden, &map[string]string{
				"message": "forbidden",
				"error":   err.Error(),
			})
			return
		}
		next(w, r)
	}
}
