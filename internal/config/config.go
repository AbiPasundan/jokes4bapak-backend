package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const MinProductionJWTSecretLength = 32

type Config struct {
	AppEnv        string
	DatabaseURL   string
	JWTSecret     string
	AdminUsername string
	AdminPassword string
	Port          string
	CronInterval  string
}

func Load() (*Config, error) {
	_ = godotenv.Load() // ignore error, it's fine if .env doesn't exist

	cfg := &Config{
		AppEnv:        strings.TrimSpace(os.Getenv("APP_ENV")),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		AdminUsername: os.Getenv("ADMIN_USERNAME"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		Port:          os.Getenv("PORT"),
		CronInterval:  os.Getenv("CRON_INTERVAL"),
	}

	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}
	if cfg.Port == "" {
		cfg.Port = "3001"
	}
	if cfg.CronInterval == "" {
		cfg.CronInterval = "*/5 * * * *"
	}

	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if strings.TrimSpace(cfg.JWTSecret) == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	if cfg.AppEnv == "production" && len(cfg.JWTSecret) < MinProductionJWTSecretLength {
		return nil, fmt.Errorf("JWT_SECRET must be at least %d characters in production", MinProductionJWTSecretLength)
	}

	return cfg, nil
}
