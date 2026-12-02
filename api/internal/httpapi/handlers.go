package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/purity-siaka/movie-recommender/api/internal/catalog"
	"gorm.io/gorm"
)

type server struct {
	db      *gorm.DB
	origins map[string]struct{}
}

func New(db *gorm.DB, allowedOrigins []string) http.Handler {
	origins := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		if cleaned := strings.TrimSpace(origin); cleaned != "" {
			origins[cleaned] = struct{}{}
		}
	}
	s := &server{db: db, origins: origins}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", s.health)
	mux.HandleFunc("GET /api/v1/genres", s.genres)
	mux.HandleFunc("GET /api/v1/movies", s.movies)
	mux.HandleFunc("GET /api/v1/movies/{id}", s.movie)
	mux.HandleFunc("GET /api/v1/recommendations", s.recommendations)
	return s.cors(mux)
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	sqlDB, err := s.db.DB()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	if err := sqlDB.PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) genres(w http.ResponseWriter, r *http.Request) {
	var genres []catalog.Genre
	if err := s.db.WithContext(r.Context()).Order("name ASC").Find(&genres).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load genres")
		return
	}
	writeJSON(w, http.StatusOK, genres)
}

func (s *server) movies(w http.ResponseWriter, r *http.Request) {
	query := s.db.WithContext(r.Context()).Model(&catalog.Movie{}).Preload("Genres")
	if term := strings.TrimSpace(r.URL.Query().Get("q")); term != "" {
		pattern := "%" + escapeLike(term) + "%"
		query = query.Where("(title ILIKE ? ESCAPE '\\' OR overview ILIKE ? ESCAPE '\\')", pattern, pattern)
	}
	if genre := strings.TrimSpace(r.URL.Query().Get("genre")); genre != "" {
		query = query.Joins("JOIN movie_genres ON movie_genres.movie_id = movies.id").
			Joins("JOIN genres ON genres.id = movie_genres.genre_id").
			Where("LOWER(genres.name) = LOWER(?)", genre)
	}
	switch r.URL.Query().Get("sort") {
	case "year":
		query = query.Order("release_year DESC").Order("rating DESC")
	case "title":
		query = query.Order("title ASC")
	default:
		query = query.Order("rating DESC").Order("release_year DESC")
	}

	var movies []catalog.Movie
	if err := query.Find(&movies).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load movies")
		return
	}
	writeJSON(w, http.StatusOK, movies)
}

func (s *server) movie(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "movie id must be a positive integer")
		return
	}
	var movie catalog.Movie
	err = s.db.WithContext(r.Context()).Preload("Genres").First(&movie, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "movie not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load movie")
		return
	}
	writeJSON(w, http.StatusOK, movie)
}

func (s *server) recommendations(w http.ResponseWriter, r *http.Request) {
	limit := 6
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 20 {
			writeError(w, http.StatusBadRequest, "limit must be between 1 and 20")
			return
		}
		limit = parsed
	}

	query := s.db.WithContext(r.Context()).Model(&catalog.Movie{}).Preload("Genres")
	if genre := strings.TrimSpace(r.URL.Query().Get("genre")); genre != "" {
		query = query.Joins("JOIN movie_genres ON movie_genres.movie_id = movies.id").
			Joins("JOIN genres ON genres.id = movie_genres.genre_id").
			Where("LOWER(genres.name) = LOWER(?)", genre)
	}

	var movies []catalog.Movie
	if err := query.Order("rating DESC").Order("release_year DESC").Limit(limit).Find(&movies).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load recommendations")
		return
	}
	writeJSON(w, http.StatusOK, movies)
}

func (s *server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if _, ok := s.origins[origin]; ok {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	return strings.ReplaceAll(value, `_`, `\_`)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	payload, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "could not encode response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(append(payload, '\n')); err != nil {
		log.Printf("write HTTP response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
