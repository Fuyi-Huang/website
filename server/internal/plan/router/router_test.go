package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"website/server/api/openapi"
	"website/server/pkg/apicontract"
	"website/server/pkg/response"
	"website/server/pkg/security"
	"website/server/pkg/ssoauth"
)

func TestPlanRouterSSOIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock Guard-Dog SSO /internal/auth/verify endpoint
	mockSSO := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("gd_sid")
		if err != nil || c.Value != "sid-ok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ssoauth.Identity{
			UserID:     101,
			Username:   "traveler",
			Nickname:   "山海行者",
			Roles:      []string{"user"},
			AuthMethod: "password",
		})
	}))
	defer mockSSO.Close()

	auth := ssoauth.NewAuthenticator(ssoauth.Config{
		Mode:       ssoauth.ModeVerify,
		SSOBaseURL: "https://sso.local.test",
		VerifyURL:  mockSSO.URL,
		CookieName: "gd_sid",
	})

	r := Setup(Dependencies{
		Auth: auth,
		CORSConfig: security.CORSConfig{
			RootDomain:        "local.test",
			BaseURL:           "https://plan.local.test",
			AllowedOrigins:    []string{"https://plan.local.test"},
			AllowHTTPOrigin:   false,
			APIPathPrefix:     "/api/",
			RequireCSRFHeader: true,
		},
		MaxUploadBytes: 5 << 20,
	})

	// 1. /healthz is public and uses unified envelope
	hw := httptest.NewRecorder()
	r.ServeHTTP(hw, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if hw.Code != http.StatusOK {
		t.Fatalf("GET /healthz expected 200, got %d", hw.Code)
	}
	var hEnv response.Envelope
	if err := json.Unmarshal(hw.Body.Bytes(), &hEnv); err != nil || hEnv.Code != response.CodeOK {
		t.Fatalf("unexpected /healthz envelope: %s", hw.Body.String())
	}

	// 2. Unauthenticated request to /api/my-plan-step/me -> 401 + login_url
	uw := httptest.NewRecorder()
	r.ServeHTTP(uw, httptest.NewRequest(http.MethodGet, "/api/my-plan-step/me", nil))
	if uw.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without cookie, got %d", uw.Code)
	}
	var uEnv struct {
		Code string `json:"code"`
		Data struct {
			LoginURL string `json:"login_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(uw.Body.Bytes(), &uEnv); err != nil {
		t.Fatalf("unmarshal 401: %v", err)
	}
	if uEnv.Code != response.CodeUnauthorized || uEnv.Data.LoginURL != "https://sso.local.test/login" {
		t.Fatalf("unexpected 401 payload: %+v", uEnv)
	}

	// 3. Authenticated request with valid gd_sid cookie -> 200 with SSO identity
	req := httptest.NewRequest(http.MethodGet, "/api/my-plan-step/me", nil)
	req.AddCookie(&http.Cookie{Name: "gd_sid", Value: "sid-ok"})
	mw := httptest.NewRecorder()
	r.ServeHTTP(mw, req)
	if mw.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid cookie, got %d body=%s", mw.Code, mw.Body.String())
	}
	var mEnv struct {
		Code string `json:"code"`
		Data struct {
			UserID   uint64 `json:"userId"`
			Username string `json:"username"`
			Nickname string `json:"nickname"`
		} `json:"data"`
	}
	if err := json.Unmarshal(mw.Body.Bytes(), &mEnv); err != nil {
		t.Fatalf("unmarshal /me: %v", err)
	}
	if mEnv.Code != response.CodeOK || mEnv.Data.UserID != 101 || mEnv.Data.Nickname != "山海行者" {
		t.Fatalf("unexpected /me response: %+v", mEnv)
	}

	// 4. Cross-origin POST without CSRF header -> 403
	pReq := httptest.NewRequest(http.MethodPost, "/api/my-plan-step/visited", nil)
	pReq.Header.Set("Origin", "https://plan.local.test")
	pReq.AddCookie(&http.Cookie{Name: "gd_sid", Value: "sid-ok"})
	pw := httptest.NewRecorder()
	r.ServeHTTP(pw, pReq)
	if pw.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when CSRF header missing, got %d", pw.Code)
	}
}

func TestRoutesMatchOpenAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := Setup(Dependencies{
		Auth:       ssoauth.NewAuthenticator(ssoauth.Config{Mode: ssoauth.ModeDisabled}),
		CORSConfig: security.CORSConfig{RootDomain: "local.test"},
	})
	apicontract.AssertMatches(t, r, openapi.Plan, "/api/my-plan-step/")
}
