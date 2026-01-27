package model

type LoginRequest struct {
	Provider string `json:"provider"`
	OAuthID  string `json:"oauth_id"`
}

type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"`
}
