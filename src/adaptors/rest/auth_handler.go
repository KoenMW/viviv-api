package rest

import (
	"context"
	"errors"
	"fmt"
	"go-api/src/domain/model"
	"go-api/src/ports/auth"
	"net/http"

	"github.com/go-pkgz/auth/token"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"google.golang.org/api/idtoken"
)

type AuthHandler struct {
	AuthMiddleware auth.AuthMiddleware
}

func RegisterAuthHandler(mux *http.ServeMux, authMiddleware auth.AuthMiddleware) {
	handler := &AuthHandler{
		AuthMiddleware: authMiddleware,
	}

	mux.HandleFunc("POST /login", handler.Login)
	mux.HandleFunc("GET /logout", handler.Logout)
}

func verifyGoogleToken(ctx context.Context, tokenStr string, clientID string) (token.User, error) {
	payload, err := idtoken.Validate(ctx, tokenStr, clientID)
	if err != nil {
		return token.User{}, err
	}

	email, ok := payload.Claims["email"].(string)
	if !ok {
		return token.User{}, fmt.Errorf("email claim not found in token")
	}

	name, ok := payload.Claims["name"].(string)
	if !ok {
		name = email
	}

	return token.User{
		ID:    payload.Subject,
		Email: email,
		Name:  name,
	}, nil
}

const appleJWKS = "https://appleid.apple.com/auth/keys"

func verifyAppleToken(ctx context.Context, tokenStr string, clientID string) (token.User, error) {
	keySet, err := jwk.Fetch(ctx, appleJWKS)
	if err != nil {
		return token.User{}, fmt.Errorf("fetch apple jwks: %w", err)
	}

	parsed, err := jwt.Parse(
		[]byte(tokenStr),
		jwt.WithKeySet(keySet),
		jwt.WithValidate(true),
		jwt.WithIssuer("https://appleid.apple.com"),
		jwt.WithAudience(clientID),
	)
	if err != nil {
		return token.User{}, fmt.Errorf("parse apple token: %w", err)
	}

	claims, err := parsed.AsMap(ctx)
	if err != nil {
		return token.User{}, errors.New("invalid apple claims")
	}

	return token.User{
		ID:    claims["sub"].(string),
		Email: claims["email"].(string),
		Name:  claims["name"].(string),
	}, nil
}

var providerVerifiers = map[string]func(ctx context.Context, tokenStr string, clientID string) (token.User, error){
	"google": verifyGoogleToken,
	"apple":  verifyAppleToken,
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	req, err := BodyReader[*model.LoginRequest](r.Body)
	if err != nil {
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": "invalid request body",
			"error":   err.Error(),
		})
		return
	}

	var user token.User

	verifyFunc, ok := providerVerifiers[req.Provider]
	if !ok {
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": fmt.Sprintf("unsupported provider: %s", req.Provider),
		})
		return
	}

	user, err = verifyFunc(r.Context(), req.OAuthID, "")

	if err != nil {
		WriteJSONResponse(w, http.StatusUnauthorized, &map[string]string{
			"message": "invalid token",
			"error":   err.Error(),
		})
		return
	}

	err = h.AuthMiddleware.GenerateJWT(w, r.Context(), &user, req.Provider)
	if err != nil {
		WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
			"message": "couldn't generate JWT",
			"error":   err.Error(),
		})
		return
	}

	WriteJSONResponse(w, http.StatusOK, &map[string]string{
		"message": "logged in successfully",
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	h.AuthMiddleware.ResetJWT(w)
	WriteJSONResponse(w, http.StatusOK, &map[string]string{
		"message": "logged out successfully",
	})
}
