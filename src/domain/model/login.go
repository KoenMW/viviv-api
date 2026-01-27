package model

import (
	"errors"
	"go-api/src/domain/core"
)

type LoginRequest struct {
	Provider string `json:"provider"`
	OAuthID  string `json:"oauth_id"`
}

func (lr *LoginRequest) Validate() error {
	if lr.Provider == "" {
		return errors.New(core.ErrMissingField + ": provider")
	}
	if lr.OAuthID == "" {
		return errors.New(core.ErrMissingField + ": oauth_id")
	}
	return nil
}

type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"`
}
