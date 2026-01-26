package auth

import "net/http"

type AuthMiddleware interface {
	SelfOrAdmin(next http.Handler) http.Handler
	Admin(next http.Handler) http.Handler
}
