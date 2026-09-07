package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend-jokes4bapak/internal/shared/auth"
	"github.com/gin-gonic/gin"
)

func TestSetupCORS_DevAndProd(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("dev without ALLOWED_ORIGINS allows origin without credentials", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("ALLOWED_ORIGINS", "")

		r := gin.New()
		r.Use(SetupCORS())
		r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "http://localhost:3001")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("expected Access-Control-Allow-Origin '*', got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Errorf("expected empty Access-Control-Allow-Credentials, got %q", got)
		}
	})

	t.Run("prod without ALLOWED_ORIGINS denies cross-origin without panicking", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("ALLOWED_ORIGINS", "")

		r := gin.New()
		r.Use(SetupCORS())
		r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "https://evil.example.com")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("expected no Access-Control-Allow-Origin in prod without ALLOWED_ORIGINS, got %q", got)
		}
	})

	t.Run("prod with explicit ALLOWED_ORIGINS allows configured origin", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("ALLOWED_ORIGINS", "https://jokes4bapak.id, https://admin.jokes4bapak.id")

		r := gin.New()
		r.Use(SetupCORS())
		r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "https://admin.jokes4bapak.id")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://admin.jokes4bapak.id" {
			t.Errorf("expected allowed origin header, got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Errorf("expected Access-Control-Allow-Credentials 'true', got %q", got)
		}
	})
}

func TestLoginRateLimiter_IsolatedAndEnforcesLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	t.Setenv("LOGIN_RATE_LIMIT_RPS", "0.01")
	t.Setenv("LOGIN_RATE_LIMIT_BURST", "2")

	r := gin.New()
	r.POST("/login", LoginRateLimiterWithContext(ctx), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.GET("/public", RateLimiterWithContext(ctx), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("attempt %d: expected 200, got %d", i+1, w.Code)
		}
	}

	// 3rd attempt should be rate limited
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", w.Code)
	}

	// Public limiter for the same IP must remain unaffected (isolated buckets)
	pubReq := httptest.NewRequest(http.MethodGet, "/public", nil)
	pubReq.RemoteAddr = "10.0.0.1:1234"
	pubW := httptest.NewRecorder()
	r.ServeHTTP(pubW, pubReq)
	if pubW.Code != http.StatusOK {
		t.Fatalf("expected public route 200, got %d", pubW.Code)
	}
}

func TestJWTAuth_SetsContextClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "test-jwt-secret-with-good-length-32ch"
	token, err := auth.GenerateJWT(secret, "superadmin")
	if err != nil {
		t.Fatalf("GenerateJWT failed: %v", err)
	}

	r := gin.New()
	r.GET("/me", JWTAuth(secret), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"username": c.GetString(ContextKeyAdminUsername),
			"role":     c.GetString(ContextKeyAdminRole),
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"username":"superadmin"`) {
		t.Errorf("expected username in response, got %s", w.Body.String())
	}
}
