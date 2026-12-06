package ssoauth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"website/server/pkg/response"
)

func TestVerifyModeAndShortCache(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var hits atomic.Int32
	mockSSO := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("X-Internal-Token") != "secret" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		cookie, err := r.Cookie("gd_sid")
		if err != nil || cookie.Value != "valid-sid" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Identity{
			UserID:     42,
			Username:   "alice",
			Nickname:   "爱丽丝",
			Roles:      []string{"user", "admin"},
			SessionID:  "sess-hash",
			AuthMethod: "passkey",
		})
	}))
	defer mockSSO.Close()

	auth := NewAuthenticator(Config{
		Mode:              ModeVerify,
		SSOBaseURL:        "https://sso.local.test",
		VerifyURL:         mockSSO.URL,
		InternalAuthToken: "secret",
		CookieName:        "gd_sid",
		CacheTTL:          5 * time.Second,
	})

	r := gin.New()
	r.GET("/protected", auth.RequireAuth(), func(c *gin.Context) {
		response.OK(c, MustIdentity(c))
	})

	// 1. Missing cookie -> 401 with unified envelope & login_url
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/protected", nil))
	if w1.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w1.Code)
	}
	var env1 struct {
		Code string `json:"code"`
		Data struct {
			LoginURL string `json:"login_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w1.Body.Bytes(), &env1); err != nil {
		t.Fatalf("unmarshal 401: %v", err)
	}
	if env1.Code != response.CodeUnauthorized || env1.Data.LoginURL != "https://sso.local.test/login" {
		t.Fatalf("unexpected 401 envelope: %+v", env1)
	}

	// 2. Valid cookie -> 200 and cached on second request
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.AddCookie(&http.Cookie{Name: "gd_sid", Value: "valid-sid"})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("iter %d: expected 200, got %d body=%s", i, w.Code, w.Body.String())
		}
	}
	if hits.Load() != 1 {
		t.Fatalf("expected mock SSO to be called once due to cache, got %d", hits.Load())
	}
}

func TestGatewayMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth := NewAuthenticator(Config{
		Mode:              ModeGateway,
		SSOBaseURL:        "https://sso.local.test",
		InternalAuthToken: "gw-secret",
	})

	r := gin.New()
	r.GET("/protected", auth.RequireAuth(), func(c *gin.Context) {
		response.OK(c, MustIdentity(c))
	})

	// Forged header without shared gateway token -> 401
	reqBad := httptest.NewRequest(http.MethodGet, "/protected", nil)
	reqBad.Header.Set("X-User-Id", "100")
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without gateway token, got %d", wBad.Code)
	}

	// Valid gateway headers -> 200
	reqOK := httptest.NewRequest(http.MethodGet, "/protected", nil)
	reqOK.Header.Set("X-Internal-Token", "gw-secret")
	reqOK.Header.Set("X-User-Id", "100")
	reqOK.Header.Set("X-Username", "bob")
	reqOK.Header.Set("X-User-Roles", "user,editor")
	wOK := httptest.NewRecorder()
	r.ServeHTTP(wOK, reqOK)
	if wOK.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid gateway headers, got %d body=%s", wOK.Code, wOK.Body.String())
	}
}

func TestDisabledMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth := NewAuthenticator(Config{
		Mode:      ModeDisabled,
		DevUserID: 7,
	})
	r := gin.New()
	r.GET("/me", auth.RequireAuth(), func(c *gin.Context) {
		id := MustIdentity(c)
		response.OK(c, gin.H{"user_id": id.UserID})
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/me", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 in disabled mode, got %d", w.Code)
	}
}
