package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"website/server/pkg/security"
)

func TestNewEngineDefaults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewEngine(EngineOptions{
		Service: "demo",
		CORS:    security.CORSConfig{RootDomain: "example.com", RequireCSRFHeader: true},
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"service":"demo"`) {
		t.Fatalf("unexpected /healthz: %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("expected security headers")
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `"code":"NOT_FOUND"`) {
		t.Fatalf("unexpected 404: %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/demo/x", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected CSRF guard 403, got %d", w.Code)
	}
}

func TestHealthCheckFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewEngine(EngineOptions{
		Service:     "demo",
		HealthCheck: func(context.Context) error { return errors.New("db down") },
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}
