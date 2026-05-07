package admin

import (
	"context"
	"fmt"

	"backend-jokes4bapak/internal/config"
	"backend-jokes4bapak/internal/modules/joke"
	"backend-jokes4bapak/internal/shared/auth"
	"backend-jokes4bapak/internal/shared/logger"
	"go.uber.org/zap"
)

type Service interface {
	Login(ctx context.Context, username, password string) (string, error)
	CreateJoke(ctx context.Context, konten string, catID string) error
	UpdateJoke(ctx context.Context, id int, konten string, catID string) error
	DeleteJoke(ctx context.Context, id int) error
}

type service struct {
	jokeRepo joke.Repository
	cfg      *config.Config
}

func NewService(jokeRepo joke.Repository, cfg *config.Config) Service {
	return &service{jokeRepo: jokeRepo, cfg: cfg}
}

func (s *service) Login(ctx context.Context, username, password string) (string, error) {
	if username != s.cfg.AdminUsername {
		logger.Log.Warn("admin login failed", zap.String("reason", "invalid username"), zap.String("username", username))
		return "", fmt.Errorf("invalid credentials")
	}
	if password != s.cfg.AdminPassword {
		logger.Log.Warn("admin login failed", zap.String("reason", "invalid password"), zap.String("username", username))
		return "", fmt.Errorf("invalid credentials")
	}
	
	logger.Log.Info("admin login success", zap.String("username", username))
	return auth.GenerateJWT(s.cfg.JWTSecret, username)
}

func (s *service) CreateJoke(ctx context.Context, konten string, catID string) error {
	_, err := s.jokeRepo.CreateJoke(ctx, konten, catID)
	return err
}

func (s *service) UpdateJoke(ctx context.Context, id int, konten string, catID string) error {
	return s.jokeRepo.UpdateJoke(ctx, id, konten, catID)
}

func (s *service) DeleteJoke(ctx context.Context, id int) error {
	return s.jokeRepo.DeleteJoke(ctx, id)
}
