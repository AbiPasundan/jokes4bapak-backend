package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend-jokes4bapak/internal/config"
	"backend-jokes4bapak/internal/middleware"
	"backend-jokes4bapak/internal/modules/joke"
	"backend-jokes4bapak/internal/shared/auth"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
	args := m.Called(ctx, konten, catID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*joke.Joke), args.Error(1)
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
	cfg := &config.Config{JWTSecret: "test-jwt-secret-with-good-length-32ch"}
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

	req3 := httptest.NewRequest(http.MethodDelete, "/admin/jokes/0", nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for id <= 0, got %d", w3.Code)
	}
}

func TestAdminHandler_CreateJoke_ValidationAndResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	adminRepo := new(mockAdminRepo)
	jokeRepo := new(mockJokeRepo)
	svc := NewService(adminRepo, jokeRepo, &config.Config{JWTSecret: "test-jwt-secret"})
	h := NewHandler(svc)

	now := time.Now().UTC().Truncate(time.Second)
	jokeRepo.On("CreateJoke", mock.Anything, "Joke bapak-bapak", "absurd").Return(&joke.Joke{
		IDJoke:     42,
		IDKategori: "absurd",
		KontenJoke: "Joke bapak-bapak",
		CreatedAt:  now,
	}, nil)
	jokeRepo.On("CreateJoke", mock.Anything, "Valid text", "unknown_cat").Return(nil, &pgconn.PgError{
		Code: pgErrForeignKey,
	})

	r := gin.New()
	r.Use(middleware.MaxBodyBytes(1024))
	r.POST("/admin/jokes", h.CreateJoke)

	t.Run("success returns 201 and created joke", func(t *testing.T) {
		body := `{"konten_joke":"  Joke bapak-bapak  ","id_kategori":" absurd "}`
		req := httptest.NewRequest(http.MethodPost, "/admin/jokes", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}

		var resp AdminJokeResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if resp.ID != 42 || resp.Konten != "Joke bapak-bapak" || resp.IDKategori != "absurd" {
			t.Errorf("unexpected response: %+v", resp)
		}
	})

	t.Run("whitespace-only konten rejected with 400", func(t *testing.T) {
		body := `{"konten_joke":"     ","id_kategori":"absurd"}`
		req := httptest.NewRequest(http.MethodPost, "/admin/jokes", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})

	t.Run("foreign key violation returns 400", func(t *testing.T) {
		body := `{"konten_joke":"Valid text","id_kategori":"unknown_cat"}`
		req := httptest.NewRequest(http.MethodPost, "/admin/jokes", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for invalid category, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("oversized body returns 413", func(t *testing.T) {
		oversized := `{"konten_joke":"` + strings.Repeat("a", 2048) + `","id_kategori":"absurd"}`
		req := httptest.NewRequest(http.MethodPost, "/admin/jokes", bytes.NewBufferString(oversized))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("expected 413, got %d: %s", w.Code, w.Body.String())
		}
	})
}

func TestAdminRoutes_MeEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "test-jwt-secret-with-good-length-32ch"
	token, err := auth.GenerateJWT(secret, "admin")
	if err != nil {
		t.Fatalf("GenerateJWT failed: %v", err)
	}

	svc := NewService(new(mockAdminRepo), new(mockJokeRepo), &config.Config{JWTSecret: secret})
	h := NewHandler(svc)

	r := gin.New()
	api := r.Group("/api")
	RegisterRoutes(api, h, secret, nil)

	// Without token -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/admin/me", nil)
	wUnauth := httptest.NewRecorder()
	r.ServeHTTP(wUnauth, reqUnauth)
	if wUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", wUnauth.Code)
	}

	// With valid token -> 200
	req := httptest.NewRequest(http.MethodGet, "/api/admin/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp AdminMeResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if resp.Username != "admin" || resp.Role != auth.RoleAdmin {
		t.Errorf("unexpected /me response: %+v", resp)
	}
}
