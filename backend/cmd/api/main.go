package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/shravastee-thakur/hireTrail/backend/internal/config"
	"github.com/shravastee-thakur/hireTrail/backend/internal/middleware"
)

func main() {
	// 1. Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 2. Setup structured logger
	var logger *slog.Logger
	if cfg.Env == "development" {
		// Human-readable key=value format for local dev
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	} else {
		// Machine-readable JSON format for production
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	slog.SetDefault(logger)

	// 3. Setup router and middleware
	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)             // Generates a unique ID for tracing
	r.Use(chimiddleware.RealIP)                // Captures the real client IP behind proxies
	r.Use(chimiddleware.Recoverer)             // Catches panics so the server doesn't crash
	r.Use(middleware.StructuredLogger(logger)) // Our custom logger

	// 4. Define health check route
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// 5. Setup HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// 6. Graceful Shutdown Setup
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Run the server in a separate goroutine (background thread)
	go func() {
		logger.Info("Server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Block main thread until we receive a kill signal (Ctrl+C)
	<-stop
	logger.Info("Shutting down server...")

	// Give existing requests 10 seconds to finish before killing the server
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}

	logger.Info("Server stopped gracefully")
}
