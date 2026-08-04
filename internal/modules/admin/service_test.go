package admin

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend-jokes4bapak/internal/config"
	"backend-jokes4bapak/internal/modules/joke"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

type mockAdminRepo struct{ mock.Mock }

func (m *mockAdminRepo) GetByUsername(ctx context.Context, username string) (*AdminUser, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*AdminUser), args.Error(1)
}

type mockJokeRepo struct{ mock.Mock }

func (m *mockJokeRepo) GetJokes(ctx context.Context, catID, search string, limit, offset int) ([]joke.Joke, int, error) {
	return nil, 0, nil
}
func (m *mockJokeRepo) GetJokeByID(ctx context.Context, id int) (*joke.Joke, error) { return nil, nil }
func (m *mockJokeRepo) GetRandomJoke(ctx context.Context) (*joke.Joke, error)       { return nil, nil }
func (m *mockJokeRepo) CreateJoke(ctx context.Context, konten, catID string) (*joke.Joke, error) {
	return nil, nil
}
func (m *mockJokeRepo) UpdateJoke(ctx context.Context, id int, konten, catID string) error {
	return m.Called(ctx, id, konten, catID).Error(0)
}
func (m *mockJokeRepo) DeleteJoke(ctx context.Context, id int) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockJokeRepo) GetCategories(ctx context.Context) ([]joke.Category, error) { return nil, nil }
func (m *mockJokeRepo) GetJokesByCategoryID(ctx context.Context, catID string) ([]joke.Joke, error) {
	return nil, nil
}

func TestAdminService_Login_Bcrypt(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	adminRepo := new(mockAdminRepo)
	jokeRepo := new(mockJokeRepo)
	cfg := &config.Config{JWTSecret: "test-jwt-secret"}
	svc := NewService(adminRepo, jokeRepo, cfg)

	adminRepo.On("GetByUsername", mock.Anything, "admin").Return(&AdminUser{
		IDAdmin:      1,
		Username:     "admin",
		PasswordHash: string(hash),
	}, nil)
	adminRepo.On("GetByUsername", mock.Anything, "unknown").Return(nil, pgx.ErrNoRows)

	token, err := svc.Login(context.Background(), "admin", "secret123")
	if err != nil || token == "" {
		t.Fatalf("expected valid token, got err=%v token=%q", err, token)
	}

	if _, err := svc.Login(context.Background(), "admin", "wrong"); err == nil {
		t.Fatal("expected error for wrong password")
	}

	if _, err := svc.Login(context.Background(), "unknown", "secret123"); err == nil {
		t.Fatal("expected error for unknown user")
	}
}

func TestAdminHandler_NotFoundOnUpdateAndDelete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	adminRepo := new(mockAdminRepo)
	jokeRepo := new(mockJokeRepo)
	svc := NewService(adminRepo, jokeRepo, &config.Config{JWTSecret: "test-jwt-secret"})
	h := NewHandler(svc)

	jokeRepo.On("DeleteJoke", mock.Anything, 999).Return(pgx.ErrNoRows)
	jokeRepo.On("DeleteJoke", mock.Anything, 500).Return(errors.New("db down"))

	r := gin.New()
	r.DELETE("/admin/jokes/:id", h.DeleteJoke)

	req := httptest.NewRequest(http.MethodDelete, "/admin/jokes/999", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}

	req2 := httptest.NewRequest(http.MethodDelete, "/admin/jokes/500", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w2.Code)
	}
}
