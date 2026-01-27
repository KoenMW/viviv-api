package rest

import (
	"encoding/json"
	"errors"
	"go-api/src/domain/core"
	"go-api/src/domain/model"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

func BodyReader[T model.Validatable](body io.ReadCloser) (T, error) {
	defer body.Close()

	zero := model.NewEntity[T]()

	data, err := io.ReadAll(body)
	if err != nil {
		return zero, errors.New(core.ErrUnableToReadBody)
	}

	if err := json.Unmarshal(data, &zero); err != nil {
		return zero, errors.New(core.ErrUnableToReadBody)
	}

	return zero, nil
}

func ParsePagination(r *http.Request) (int, int) {
	q := r.URL.Query()

	page := 1
	perPage := 10

	if v := q.Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
		}
	}

	if v := q.Get("per_page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			perPage = n
		}
	}

	return page, perPage
}

func ParseTopic(r *http.Request) (string, error) {
	topic := r.PathValue("topic")

	if topic == "" {
		return topic, errors.New(core.MissingTopic)
	}

	return topic, nil
}

func WriteJSONResponse[T any](w http.ResponseWriter, statusCode int, data *T) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	return json.NewEncoder(w).Encode(data)
}

func ParsePathID(r *http.Request) (uuid.UUID, error) {
	idStr := r.PathValue("id")
	if idStr == "" {
		return uuid.Nil, errors.New(core.EmptyId)
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, errors.New(core.InvalidId)
	}

	return id, nil
}

func CORSHandler(next http.Handler) http.Handler {
	env := os.Getenv("ENV")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[INFO] CORSHandler: Handling request %s %s", r.Method, r.URL.Path)
		origin := r.Header.Get("Origin")

		if env == "dev" || strings.HasSuffix(origin, ".github.io") {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}

		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
