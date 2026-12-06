package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestUnifiedEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/ok", func(c *gin.Context) {
		OK(c, gin.H{"hello": "world"})
	})
	r.GET("/err", func(c *gin.Context) {
		FailWithData(c, http.StatusUnauthorized, CodeUnauthorized, "请先登录", gin.H{"login_url": "https://sso.local.test/login"})
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ok", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var env Envelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if env.Code != CodeOK {
		t.Fatalf("expected code OK, got %q", env.Code)
	}

	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/err", nil))
	if w2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w2.Code)
	}
	var env2 Envelope
	if err := json.Unmarshal(w2.Body.Bytes(), &env2); err != nil {
		t.Fatalf("unmarshal err: %v", err)
	}
	if env2.Code != CodeUnauthorized || env2.Message != "请先登录" {
		t.Fatalf("unexpected error envelope: %+v", env2)
	}
}
