package router

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shravastee-thakur/hireTrail/backend/internal/handler"
	"github.com/shravastee-thakur/hireTrail/backend/internal/middleware"
)

func NewRouter(
	logger *slog.Logger,
	pool *pgxpool.Pool,
	userHandler *handler.UserHandler,
	companyHandler *handler.CompanyHandler,
	appHandler *handler.ApplicationHandler,
) *chi.Mux {
	r := chi.NewRouter()

	// Global Middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.StructuredLogger(logger))

	// Health and Readiness
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// A readiness check specifically for the database connection
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"db unavailable"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ready"}`))
	})

	// User Routes
	r.Post("/users", userHandler.Create)
	r.Get("/users/{email}", userHandler.GetByEmail)

	// Company Routes
	r.Post("/companies", companyHandler.Create)

	// Application Routes
	r.Post("/applications", appHandler.Create)
	r.Get("/applications/{id}", appHandler.GetByID)
	r.Get("/applications/user/{userID}", appHandler.ListByUser)

	return r
}
