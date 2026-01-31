package rest

import (
	"go-api/src/domain/core"
	"go-api/src/domain/model"
	authMiddleware "go-api/src/ports/auth"
	"go-api/src/ports/service"
	"net/http"

	"github.com/google/uuid"
)

type QuestionnaireHandler struct {
	service service.QuestionnaireService
}

func (h *QuestionnaireHandler) Create(w http.ResponseWriter, r *http.Request) {
	createDTO, err := BodyReader[*model.CreateQuestionnaireDTO](r.Body)
	if err != nil {
		WriteJSONResponse(
			w, http.StatusBadRequest, &map[string]string{
				"message": "Invalid request body",
				"error":   err.Error(),
			},
		)
		return
	}

	err = createDTO.Validate()
	if err != nil {
		WriteJSONResponse(
			w, http.StatusBadRequest, &map[string]string{
				"message": "Validation failed",
				"error":   err.Error(),
			},
		)
		return
	}

	createdEntity, err := h.service.Create(r.Context(), createDTO)
	if err != nil {
		WriteJSONResponse(
			w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to create questionnaire",
				"error":   err.Error(),
			},
		)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, &createdEntity)
}

func (h *QuestionnaireHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePathID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	questionnaire, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		WriteJSONResponse(
			w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to retrieve questionnaire",
				"error":   err.Error(),
			},
		)
		return
	}
	WriteJSONResponse(w, http.StatusOK, &questionnaire)
}

func (h *QuestionnaireHandler) List(w http.ResponseWriter, r *http.Request) {
	page, perPage := ParsePagination(r)
	questionnaires, err := h.service.List(r.Context(), perPage, page)
	if err != nil {
		WriteJSONResponse(
			w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to list questionnaires",
				"error":   err.Error(),
			},
		)
		return
	}
	WriteJSONResponse(w, http.StatusOK, &questionnaires)
}

func (h *QuestionnaireHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePathID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	updateDTO, err := BodyReader[*model.QuestionnaireDTO](r.Body)
	if err != nil {
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
		return
	}
	if err := updateDTO.Validate(); err != nil {
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": "Validation failed",
			"error":   err.Error(),
		})
		return
	}
	updatedEntity, err := h.service.Update(r.Context(), id, updateDTO)
	if err != nil {
		switch err.Error() {
		case core.EntityNotFound:
			WriteJSONResponse(w, http.StatusNotFound, &map[string]string{
				"message": "Entity not found",
				"error":   err.Error(),
			})
			return
		case core.InternalServerError:
			WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to update entity",
				"error":   err.Error(),
			})
			return
		default:
			WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to update entity",
				"error":   err.Error(),
			})
			return
		}
	}
	WriteJSONResponse(w, http.StatusOK, &updatedEntity)
}

func (h *QuestionnaireHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePathID(r)
	if err != nil {
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": "Invalid ID",
			"error":   err.Error(),
		})
		return
	}

	deletedID, err := h.service.Delete(r.Context(), id)
	if err != nil {
		switch err.Error() {
		case core.EntityNotFound, core.ProviderNotFound:
			WriteJSONResponse(w, http.StatusNotFound, &map[string]string{
				"message": "Entity not found",
				"error":   err.Error(),
			})
			return
		default:
			WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to delete entity",
				"error":   err.Error(),
			})
			return
		}
	}

	WriteJSONResponse(w, http.StatusOK, &map[string]uuid.UUID{
		"deleted_id": deletedID,
	})
}

func (h *QuestionnaireHandler) Count(w http.ResponseWriter, r *http.Request) {
	count, err := h.service.Count(r.Context())
	if err != nil {
		WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
			"message": "Failed to count questionnaires",
			"error":   err.Error(),
		})
		return
	}

	WriteJSONResponse(w, http.StatusOK, &map[string]int{
		"count": count,
	})
}

func RegisterQuestionnaireHandler(mux *http.ServeMux, auth authMiddleware.AuthMiddleware, s service.QuestionnaireService) {
	handler := &QuestionnaireHandler{
		service: s,
	}

	// ! still needs auth middleware integration
	RegisterCRUD(mux, "/questionnaires", handler)
}
