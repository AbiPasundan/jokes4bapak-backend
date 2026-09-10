package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"backend-jokes4bapak/internal/config"
	"backend-jokes4bapak/internal/modules/joke"
	"backend-jokes4bapak/internal/shared/auth"
	"backend-jokes4bapak/internal/shared/logger"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

const (
	MaxJokeLength       = 2000
	MaxCategoryIDLength = 100
	pgErrForeignKey     = "23503"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidCategory    = errors.New("invalid category id")

	// Precomputed valid bcrypt hash used to equalize login response timing
	// when a username does not exist.
	dummyPasswordHash []byte
)

func init() {
	hash, err := bcrypt.GenerateFromPassword([]byte("dummy-timing-equalization-secret"), bcrypt.DefaultCost)
	if err == nil {
		dummyPasswordHash = hash
	}
}

type Service interface {
	Login(ctx context.Context, username, password string) (string, error)
	CreateJoke(ctx context.Context, konten string, catID string) (*joke.Joke, error)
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

func validateJokeInput(konten, catID string) (string, string, error) {
	konten = strings.TrimSpace(konten)
	catID = strings.TrimSpace(catID)

	if konten == "" {
		return "", "", fmt.Errorf("%w: konten_joke cannot be empty", ErrInvalidInput)
	}
	if utf8.RuneCountInString(konten) > MaxJokeLength {
		return "", "", fmt.Errorf("%w: konten_joke exceeds maximum length of %d characters", ErrInvalidInput, MaxJokeLength)
	}
	if catID == "" {
		return "", "", fmt.Errorf("%w: id_kategori cannot be empty", ErrInvalidInput)
	}
	if utf8.RuneCountInString(catID) > MaxCategoryIDLength {
		return "", "", fmt.Errorf("%w: id_kategori exceeds maximum length of %d characters", ErrInvalidInput, MaxCategoryIDLength)
	}

	return konten, catID, nil
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgErrForeignKey
}

func (s *service) Login(ctx context.Context, username, password string) (string, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return "", ErrInvalidCredentials
	}

	adminUser, err := s.adminRepo.GetByUsername(ctx, username)
	if err != nil {
		if len(dummyPasswordHash) > 0 {
			_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(password))
		}
		logger.Log.Warn("admin login failed", zap.String("reason", "invalid username or password"), zap.String("username", username))
		return "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(adminUser.PasswordHash), []byte(password)); err != nil {
		logger.Log.Warn("admin login failed", zap.String("reason", "invalid username or password"), zap.String("username", username))
		return "", ErrInvalidCredentials
	}

	logger.Log.Info("admin login success", zap.String("username", adminUser.Username))
	return auth.GenerateJWT(s.cfg.JWTSecret, adminUser.Username)
}

func (s *service) CreateJoke(ctx context.Context, konten string, catID string) (*joke.Joke, error) {
	konten, catID, err := validateJokeInput(konten, catID)
	if err != nil {
		return nil, err
	}

	created, err := s.jokeRepo.CreateJoke(ctx, konten, catID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrInvalidCategory
		}
		return nil, err
	}

	return created, nil
}

func (s *service) UpdateJoke(ctx context.Context, id int, konten string, catID string) error {
	konten, catID, err := validateJokeInput(konten, catID)
	if err != nil {
		return err
	}

	if err := s.jokeRepo.UpdateJoke(ctx, id, konten, catID); err != nil {
		if isForeignKeyViolation(err) {
			return ErrInvalidCategory
		}
		return err
	}

	return nil
}

func (s *service) DeleteJoke(ctx context.Context, id int) error {
	return s.jokeRepo.DeleteJoke(ctx, id)
}
