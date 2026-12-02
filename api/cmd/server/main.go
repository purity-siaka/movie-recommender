package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/purity-siaka/movie-recommender/api/internal/database"
	"github.com/purity-siaka/movie-recommender/api/internal/httpapi"
)

func main() {
	db, err := database.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}

	if err := database.MigrateAndSeed(db); err != nil {
		log.Fatalf("initialize catalog: %v", err)
	}

	origins := strings.Split(envOr("CORS_ORIGINS", "http://localhost:3000"), ",")
	handler := httpapi.New(db, origins)
	server := &http.Server{
		Addr:              ":" + envOr("PORT", "8080"),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("movie API listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("serve HTTP: %v", err)
	}
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
