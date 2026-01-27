package handler

import (
	"net/http"
)

type ProviderHanlder interface {
	Basehandler
	GetByScore(w http.ResponseWriter, r *http.Request)
	GetByCategory(w http.ResponseWriter, r *http.Request)
}
