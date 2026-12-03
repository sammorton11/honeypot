package main

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/sammorton11/honeypot-proxy/internal/geoip"
	"github.com/sammorton11/honeypot-proxy/internal/handlers"
	"github.com/sammorton11/honeypot-proxy/internal/repository"
)

const REQUEST_LIMIT = 100
const WINDOW_LENGTH = time.Minute

func main() {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	repo, err := repository.NewAttemptStore(context.Background())
	if err != nil {
		log.Fatal("Error: ", err)
	}

	origins := []string{"http://localhost:5174", "http://localhost:5173"}
	if env := os.Getenv("CORS_ALLOWED_ORIGINS"); env != "" {
		origins = strings.Split(env, ",")
	}

	r.Use(httprate.LimitAll(REQUEST_LIMIT, WINDOW_LENGTH))

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: origins,
		AllowedMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization", "X-API-KEY"},
	}))

	r.Post("/api/attempt", handlers.InsertAttempt(repo, geoip.Lookup))
	r.Post("/api/auth/google", handlers.GoogleAuth(
		os.Getenv("ALLOWED_EMAIL"),
		os.Getenv("API_SECRET_KEY"),
		os.Getenv("GOOGLE_CLIENT_ID"),
	))

	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware)
		r.Delete("/api/attempts", handlers.DeleteAll(repo))
		r.Delete("/api/attempt/{id}", handlers.DeleteByID(repo))
		r.Get("/api/attempts", handlers.GetAllAttempts(repo))
		r.Get("/api/attempt/{id}", handlers.GetAttemptByID(repo))
	})

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if err := repo.Health(r.Context()); err != nil {
			http.Error(w, `{"status":"unhealthy"}`, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"healthy"}`))
	})

	log.Printf("Server running on %s\n", ":8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// Middleware to protect internal endpoints
func AuthMiddleware(next http.Handler) http.Handler {
	hf := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		apiKeyFromRequest := r.Header.Get("X-API-KEY")
		secretKey := os.Getenv("API_SECRET_KEY")

		if secretKey == "" {
			http.Error(w, "Server misconfigured: missing secret key", http.StatusInternalServerError)
			return
		}

		keyCompare := subtle.ConstantTimeCompare([]byte(apiKeyFromRequest), []byte(secretKey)) == 1

		if keyCompare {
			next.ServeHTTP(w, r)
		} else {
			http.Error(w, "Get out!", http.StatusUnauthorized)
			return
		}
	})

	return http.HandlerFunc(hf)
}
