package routes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type mockDBPinger struct {
	err error
}

func (m mockDBPinger) Ping(ctx context.Context) error {
	return m.err
}

func TestHealthAndReadinessEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("GET /health returns 200 ok", func(t *testing.T) {
		r := gin.New()
		SetupRoutes(r, nil, nil, nil, nil, nil, "test-secret", nil, false)

		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}

		var body map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if body["status"] != "ok" {
			t.Errorf("expected status 'ok', got %q", body["status"])
		}
	})

	t.Run("GET /ready returns 200 when database ping succeeds", func(t *testing.T) {
		r := gin.New()
		SetupRoutes(r, mockDBPinger{err: nil}, nil, nil, nil, nil, "test-secret", nil, false)

		req := httptest.NewRequest(http.MethodGet, "/ready", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}

		var body map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if body["status"] != "ok" || body["database"] != "up" {
			t.Errorf("unexpected response body: %+v", body)
		}
	})

	t.Run("GET /ready returns 503 when database ping fails", func(t *testing.T) {
		r := gin.New()
		SetupRoutes(r, mockDBPinger{err: errors.New("connection refused")}, nil, nil, nil, nil, "test-secret", nil, false)

		req := httptest.NewRequest(http.MethodGet, "/ready", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected 503, got %d", w.Code)
		}

		var body map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if body["status"] != "unavailable" || body["database"] != "down" {
			t.Errorf("unexpected response body: %+v", body)
		}
	})

	t.Run("GET /ready returns 503 when database pinger is nil", func(t *testing.T) {
		r := gin.New()
		SetupRoutes(r, nil, nil, nil, nil, nil, "test-secret", nil, false)

		req := httptest.NewRequest(http.MethodGet, "/ready", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected 503, got %d", w.Code)
		}
	})
}
