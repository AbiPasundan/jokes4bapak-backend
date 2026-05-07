package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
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
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		AdminUsername: os.Getenv("ADMIN_USERNAME"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		Port:          os.Getenv("PORT"),
		CronInterval:  os.Getenv("CRON_INTERVAL"),
	}

	if cfg.Port == "" {
		cfg.Port = "3001"
	}
	if cfg.CronInterval == "" {
		cfg.CronInterval = "*/5 * * * *"
	}

	return cfg, nil
}
