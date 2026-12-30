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

	"github.com/shravastee-thakur/hireTrail/backend/internal/config"
	"github.com/shravastee-thakur/hireTrail/backend/internal/database"
	"github.com/shravastee-thakur/hireTrail/backend/internal/handler"
	"github.com/shravastee-thakur/hireTrail/backend/internal/repository"
	"github.com/shravastee-thakur/hireTrail/backend/internal/router"
	"github.com/shravastee-thakur/hireTrail/backend/internal/service"
	appvalidator "github.com/shravastee-thakur/hireTrail/backend/internal/validator"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize validator
	appvalidator.Init()

	var logger *slog.Logger
	if cfg.Env == "development" {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	} else {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	slog.SetDefault(logger)

	// Connect to PostgreSQL
	pool, err := database.Connect(cfg)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	// Ensure the pool is closed when the application stops
	defer pool.Close()
	logger.Info("Connected to PostgreSQL")

	userRepo := repository.NewUserRepository(pool)
	companyRepo := repository.NewCompanyRepository(pool)
	appRepo := repository.NewApplicationRepository(pool)
	eventRepo := repository.NewEventRepository(pool)

	jwtManager := service.NewJWTManager(cfg.AccessSecret)

	userSvc := service.NewUserService(userRepo)
	authSvc := service.NewAuthService(userRepo, jwtManager)
	companySvc := service.NewCompanyService(companyRepo)
	appSvc := service.NewApplicationService(appRepo, companyRepo, eventRepo)

	isProd := cfg.Env == "production"
	authHandler := handler.NewAuthHandler(authSvc, isProd)
	userHandler := handler.NewUserHandler(userSvc)
	companyHandler := handler.NewCompanyHandler(companySvc)
	appHandler := handler.NewApplicationHandler(appSvc)

	r := router.NewRouter(logger, pool, jwtManager, authHandler, userHandler, companyHandler, appHandler)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		logger.Info("Server listening", "env", cfg.Env, "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-stop
	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}

	logger.Info("Server stopped gracefully")
}
