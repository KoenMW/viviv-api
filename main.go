package main

import (
	"go-api/src/adaptors/db"
	migration "go-api/src/adaptors/db/migrations"
	"go-api/src/adaptors/rest"
	"go-api/src/auth"
	"go-api/src/domain/service"
	"go-api/src/prometheus"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		rest.WriteJSONResponse(w, http.StatusOK, &map[string]string{"status": "ok", "version": "0.0.1"})
	})

	dbAdapter := db.NewBun()
	migration.NewMigrations(dbAdapter)

	userRepo := db.NewUserRepository(dbAdapter)
	userService := service.NewUserService(userRepo)

	authMiddleware := auth.NewAuthMiddleware(userService)

	rest.RegisterUserHandler(mux, authMiddleware, userService)
	rest.RegisterAuthHandler(mux, authMiddleware)

	questionRepo := db.NewQuestionRepository(dbAdapter)
	questionService := service.NewQuestionService(questionRepo)
	rest.RegisterQuestionHandler(mux, authMiddleware, questionService)

	topicRepo := db.NewTopicRepository(dbAdapter)
	topicService := service.NewTopicService(topicRepo)
	rest.RegisterTopicHandler(mux, authMiddleware, topicService)

	questionnaireRepo := db.NewQuestionnaireRepository(dbAdapter)
	questionnaireService := service.NewQuestionnaireService(questionnaireRepo)
	rest.RegisterQuestionnaireHandler(mux, authMiddleware, questionnaireService)

	handler := prometheus.PrometheusMiddleware(mux)
	handler = rest.CORSHandler(handler)
	handler = authMiddleware.Trace(handler)

	log.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
