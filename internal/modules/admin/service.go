package admin

import (
	"context"
	"fmt"

	"backend-jokes4bapak/internal/config"
	"backend-jokes4bapak/internal/modules/joke"
	"backend-jokes4bapak/internal/shared/auth"
	"backend-jokes4bapak/internal/shared/logger"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Login(ctx context.Context, username, password string) (string, error)
	CreateJoke(ctx context.Context, konten string, catID string) error
	UpdateJoke(ctx context.Context, id int, konten string, catID string) error
	DeleteJoke(ctx context.Context, id int) error
}

type service struct {
	adminRepo Repository
	jokeRepo  joke.Repository
	cfg       *config.Config
}

func NewService(adminRepo Repository, jokeRepo joke.Repository, cfg *config.Config) Service {
	return &service{adminRepo: adminRepo, jokeRepo: jokeRepo, cfg: cfg}
}

func (s *service) Login(ctx context.Context, username, password string) (string, error) {
	adminUser, err := s.adminRepo.GetByUsername(ctx, username)
	if err != nil {
		logger.Log.Warn("admin login failed", zap.String("reason", "invalid username or password"), zap.String("username", username))
		return "", fmt.Errorf("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(adminUser.PasswordHash), []byte(password)); err != nil {
		logger.Log.Warn("admin login failed", zap.String("reason", "invalid username or password"), zap.String("username", username))
		return "", fmt.Errorf("invalid credentials")
	}

	logger.Log.Info("admin login success", zap.String("username", adminUser.Username))
	return auth.GenerateJWT(s.cfg.JWTSecret, adminUser.Username)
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
