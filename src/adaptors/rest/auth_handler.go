package rest

import (
	"context"
	"fmt"
	"go-api/src/domain/model"
	"go-api/src/ports/auth"
	"net/http"

	"github.com/go-pkgz/auth/token"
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

func (h *AuthHandler) verifyGoogleToken(ctx context.Context, tokenStr string, clientID string) (token.User, error) {
	payload, err := idtoken.Validate(ctx, tokenStr, clientID)
	if err != nil {
		return token.User{}, err
	}

	return token.User{
		ID:    payload.Subject,
		Email: payload.Claims["email"].(string),
	}, nil
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	req, err := BodyReader[model.LoginRequest](r)
	if err != nil {
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": "invalid request body",
			"error":   err.Error(),
		})
		return
	}

	var user token.User

	switch req.Provider {
	case "google":
		user, err = h.verifyGoogleToken(r.Context(), req.OAuthID, "")
	default:
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": fmt.Sprintf("unsupported provider: %s", req.Provider),
		})
		return
	}

	if err != nil {
		WriteJSONResponse(w, http.StatusUnauthorized, &map[string]string{
			"message": "invalid token",
			"error":   err.Error(),
		})
		return
	}

	err = h.AuthMiddleware.GenerateJWT(w, &user, req.Provider)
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
