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
	"github.com/go-pkgz/auth/provider"
	"github.com/go-pkgz/auth/token"
)

type authMiddleware struct {
	userservice  service.UserService
	authservice  *auth.Service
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
		TokenDuration:  15 * time.Minute,
		CookieDuration: 24 * time.Hour,
		Issuer:         "viviv-api",
	}

	service := auth.NewService(options)

	appleCfg := provider.AppleConfig{
		TeamID:   os.Getenv("AEXMPL_APPLE_TID"),
		ClientID: os.Getenv("AEXMPL_APPLE_CID"),
		KeyID:    os.Getenv("AEXMPL_APPLE_KEYID"),
	}

	service.AddProvider("google", os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"))
	if err := service.AddAppleProvider(appleCfg, provider.LoadApplePrivateKeyFromFile("PATH_TO_PRIVATE_KEY_FILE")); err != nil {
		log.Fatalf("[ERROR] failed create to AppleProvider: %v", err)
	}

	m := service.Middleware()

	return &authMiddleware{
		userservice:  userService,
		authservice:  service,
		middleware:   &m,
		tokenservice: service.TokenService(),
	}
}

func (a *authMiddleware) Trace(next http.Handler) http.Handler {
	return a.middleware.Trace(next)
}

func (a *authMiddleware) mergeWithDBUser(ctx context.Context, pUser *token.User, provider string) (*token.User, error) {
	user, err := a.userservice.GetOrCreateByOAuthID(ctx, pUser, provider)
	if err != nil {
		return nil, err
	}
	return &token.User{
		ID:    user.OauthID,
		Email: user.Email,
		Name:  user.Name,
	}, nil
}

func (a *authMiddleware) GenerateJWT(w http.ResponseWriter, ctx context.Context, user *token.User, provider string) error {
	user, err := a.mergeWithDBUser(ctx, user, provider)
	if err != nil {
		return err
	}

	claims := token.Claims{
		User: user,
	}

	_, err = a.tokenservice.Set(w, claims)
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
