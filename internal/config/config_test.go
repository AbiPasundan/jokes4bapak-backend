package config

import "testing"

func TestLoad_Validation(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "some-secret")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when DATABASE_URL is empty")
	}

	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when JWT_SECRET is empty")
	}

	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")
	t.Setenv("JWT_SECRET", "super-secret-key")
	t.Setenv("APP_ENV", "development")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.Port != "3001" {
		t.Errorf("expected default port 3001, got %s", cfg.Port)
	}
	if cfg.CronInterval != "*/5 * * * *" {
		t.Errorf("expected default cron interval */5 * * * *, got %s", cfg.CronInterval)
	}

	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "too-short-secret")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when JWT_SECRET is too short in production")
	}

	t.Setenv("JWT_SECRET", "a-very-strong-production-jwt-secret-key-32chars")
	if _, err := Load(); err != nil {
		t.Fatalf("expected no error with strong JWT_SECRET in production, got %v", err)
	}
}
