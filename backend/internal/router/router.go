package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shravastee-thakur/hireTrail/backend/internal/handler"
	"github.com/shravastee-thakur/hireTrail/backend/internal/middleware"
	"github.com/shravastee-thakur/hireTrail/backend/internal/service"
)

func NewRouter(
	logger *slog.Logger,
	pool *pgxpool.Pool,
	jwtManager *service.JWTManager,
	authHandler *handler.AuthHandler,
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

	// User Routes
	r.Post("/users", userHandler.Create)
	authLimiter := middleware.NewRateLimiter(5, time.Minute)
	r.Route("/auth", func(r chi.Router) {
		r.Use(middleware.RateLimitMiddleware(authLimiter))
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.Refresh)
		r.With(middleware.AuthMiddleware(jwtManager)).Post("/logout", authHandler.Logout)
	})

	// Protected Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(jwtManager))

		r.Post("/companies", companyHandler.Create)
		r.Patch("/companies/{id}", companyHandler.Update)
		r.Delete("/companies/{id}", companyHandler.Delete)

		r.Post("/applications", appHandler.Create)
		r.Get("/applications", appHandler.List)
		r.Get("/applications/{id}", appHandler.GetByID)
		r.Patch("/applications/{id}", appHandler.Update)
		r.Delete("/applications/{id}", appHandler.Delete)
		r.Post("/applications/{id}/status", appHandler.UpdateStatus)
		r.Post("/applications/{id}/notes", appHandler.AddNote)
		r.Get("/applications/{id}/timeline", appHandler.GetTimeline)
	})

	return r
}
