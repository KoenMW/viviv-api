package rest

import (
	"net/http"

	"go-api/src/domain/core"
	"go-api/src/domain/model"
	authMiddleware "go-api/src/ports/auth"
	portService "go-api/src/ports/service"
)

type ProviderHandler struct {
	*Basehandler[*model.Provider, *model.ProviderDTO, *model.CreateProviderDTO, portService.ProviderService]
}

func RegisterProviderHandler(mux *http.ServeMux, auth authMiddleware.AuthMiddleware, s portService.ProviderService) {
	handler := &ProviderHandler{
		&Basehandler[*model.Provider, *model.ProviderDTO, *model.CreateProviderDTO, portService.ProviderService]{
			service: s,
		},
	}

	// ! still needs auth middleware integration

	mux.HandleFunc("POST /providers", handler.Create)
	mux.HandleFunc("GET /providers", handler.List)
	mux.HandleFunc("GET /providers/{id}", handler.GetByID)
	mux.HandleFunc("GET /providers/topic/{topic}", handler.GetByTopic)
	mux.HandleFunc("GET /providers/by-score", handler.GetByScore)
	mux.HandleFunc("GET /providers/count", handler.Count)
	mux.HandleFunc("PUT /providers/{id}", handler.Update)
	mux.HandleFunc("DELETE /providers/{id}", handler.Delete)
}

func (h *ProviderHandler) GetByScore(w http.ResponseWriter, r *http.Request) {
	result, err := BodyReader[*model.Result](r.Body)
	if err != nil {
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
		return
	}

	providers, err := h.service.GetByScore(r.Context(), result)
	if err != nil {
		switch err.Error() {
		case core.InvalidResultAmount:
			WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
				"messge": "Invalid number of scores provided",
				"error":  err.Error(),
			})
			return
		case core.PostcodeNotSupported:
			WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
				"message": "Provided postcode is not supported",
				"error":   err.Error(),
			})
			return
		default:
			WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to retrieve providers",
				"error":   err.Error(),
			})
			return
		}
	}

	WriteJSONResponse(w, http.StatusOK, &providers)
}

func (h *ProviderHandler) GetByTopic(w http.ResponseWriter, r *http.Request) {
	page, perPage := ParsePagination(r)
	topic, err := ParseTopic(r)
	if err != nil {
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": "Topic was not provided",
			"error":   err.Error(),
		})
		return
	}

	providers, err := h.service.GetByTopic(r.Context(), topic, perPage, page)
	if err != nil {
		switch err.Error() {
		case core.TopicNotFound:
			WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
				"message": "Provided topic does not exist",
				"error":   err.Error(),
			})
		default:
			WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to list entities",
				"error":   err.Error(),
			})
		}
		return
	}

	WriteJSONResponse(w, http.StatusOK, &providers)
}
