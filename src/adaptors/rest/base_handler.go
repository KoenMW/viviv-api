package rest

import (
	"go-api/src/domain/core"
	"go-api/src/domain/model"
	"go-api/src/ports/repository"
	"go-api/src/ports/service"
	"log"
	"net/http"

	"github.com/google/uuid"
)

type Basehandler[T model.BaseEntity, DTO model.BaseDTO[T], CreateDTO model.BaseCreateDTO[T], S service.BaseService[T, DTO, CreateDTO, repository.BaseRepository[T]]] struct {
	service S
}

func (h *Basehandler[T, DTO, CreateDTO, S]) Create(w http.ResponseWriter, r *http.Request) {
	createDTO, err := BodyReader[CreateDTO](r.Body)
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
				"message": "Failed to create entity",
				"error":   err.Error(),
			},
		)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, &createdEntity)
}

func (h *Basehandler[T, DTO, CreateDTO, S]) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePathID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	entity, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Entity not found", http.StatusNotFound)
		return
	}

	WriteJSONResponse(w, http.StatusOK, &entity)
}

func (h *Basehandler[T, DTO, CreateDTO, S]) List(w http.ResponseWriter, r *http.Request) {
	page, perPage := ParsePagination(r)
	entities, err := h.service.List(r.Context(), perPage, page)
	if err != nil {
		WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
			"message": "Failed to list entities",
			"error":   err.Error(),
		})
		return
	}

	WriteJSONResponse(w, http.StatusOK, &entities)
}

func (h *Basehandler[T, DTO, CreateDTO, S]) Update(w http.ResponseWriter, r *http.Request) {
	id, err := ParsePathID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updateDTO, err := BodyReader[DTO](r.Body)
	if err != nil {
		WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
		return
	}

	if err := updateDTO.Validate(); err != nil {
		log.Println("Validation error:", err)
		switch err.Error() {
		case core.EmptyName, core.EmptyCity, core.EmptyPostcode, core.EmptyStreet, core.EmptyHouseNumber,
			core.EmptyTopic, core.EmptyCoordsX, core.EmptyCoordsY, core.ErrUnableToReadBody, core.InvalidTopicID:
			WriteJSONResponse(w, http.StatusBadRequest, &map[string]string{
				"message": "Validation failed",
				"error":   err.Error(),
			})
		case core.ProviderNotFound, core.EntityNotFound:
			WriteJSONResponse(w, http.StatusNotFound, &map[string]string{
				"message": "Entity not found",
				"error":   err.Error(),
			})
		default:
			WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to validate update DTO",
				"error":   err.Error(),
			})
		}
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

func (h *Basehandler[T, DTO, CreateDTO, S]) Delete(w http.ResponseWriter, r *http.Request) {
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
		default:
			WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
				"message": "Failed to delete entity",
				"error":   err.Error(),
			})
		}
	}

	WriteJSONResponse(w, http.StatusNoContent, &map[string]uuid.UUID{
		"deleted_id": deletedID,
	})
}

func (h *Basehandler[T, DTO, CreateDTO, S]) Count(w http.ResponseWriter, r *http.Request) {
	count, err := h.service.Count(r.Context())
	if err != nil {
		WriteJSONResponse(w, http.StatusInternalServerError, &map[string]string{
			"message": "Failed to count entities",
			"error":   err.Error(),
		})
		return
	}

	WriteJSONResponse(w, http.StatusOK, &map[string]int{
		"count": count,
	})
}
