package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Env           string
	Port          string
	DatabaseURL   string
	AccessSecret  string
	RefreshSecret string
	ShutdownTimeout time.Duration
}

func Load() (*Config, error) {
	// .env in local dev. On Render there is no .env, real env vars are used.
	_ = godotenv.Load()

	cfg := &Config{
		Env:           getEnv("ENV", "development"),
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		AccessSecret:  os.Getenv("JWT_ACCESS_SECRET"),
		RefreshSecret: os.Getenv("JWT_REFRESH_SECRET"),
		ShutdownTimeout: 10 * time.Second,
	}

	if cfg.Env != "development" && cfg.Env != "production" && cfg.Env != "testing" {
		return nil, fmt.Errorf("invalid ENV: must be development, production, or testing")
	}
	
	if cfg.DatabaseURL == "" || cfg.AccessSecret == "" || cfg.RefreshSecret == "" {
		return nil, fmt.Errorf("missing required env: DATABASE_URL, ACCESS_SECRET, REFRESH_SECRET")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}