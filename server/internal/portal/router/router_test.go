package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"website/server/api/openapi"
	"website/server/internal/portal/model"
	"website/server/internal/portal/repository"
	"website/server/internal/portal/service"
	"website/server/pkg/apicontract"
	"website/server/pkg/security"
	"website/server/pkg/ssoauth"
)

const origin = "https://www.local.test"

func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	mockSSO := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("gd_sid")
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		roles := []string{"user"}
		if c.Value == "sid-admin" {
			roles = append(roles, "admin")
		}
		_ = json.NewEncoder(w).Encode(ssoauth.Identity{UserID: 7, Username: c.Value, Roles: roles})
	}))
	t.Cleanup(mockSSO.Close)

	repo := repository.NewMemoryAppRepository(
		model.PortalApp{Code: "my-plan-step", Name: "步履印记", EntryURL: "/my-plan-step/", Status: model.StatusOnline},
		model.PortalApp{Code: "ops", Name: "运维台", EntryURL: "/ops/", Status: model.StatusOnline, VisibleRoles: []string{"admin"}},
	)
	return Setup(Dependencies{
		AppSvc: service.NewAppService(repo, service.EntryPolicy{RootDomain: "local.test"}),
		Auth: ssoauth.NewAuthenticator(ssoauth.Config{
			Mode:       ssoauth.ModeVerify,
			SSOBaseURL: "https://sso.local.test",
			VerifyURL:  mockSSO.URL,
		}),
		CORSConfig: security.CORSConfig{RootDomain: "local.test", RequireCSRFHeader: true},
		AdminRole:  "admin",
	})
}

func do(r *gin.Engine, method, path, sid, body string) *httptest.ResponseRecorder {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.Header.Set("Origin", origin)
	req.Header.Set("X-Requested-With", "fetch")
	if sid != "" {
		req.AddCookie(&http.Cookie{Name: "gd_sid", Value: sid})
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func appCodes(t *testing.T, w *httptest.ResponseRecorder) []string {
	t.Helper()
	var env struct {
		Data []model.PortalApp `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v body=%s", err, w.Body.String())
	}
	out := make([]string, 0, len(env.Data))
	for _, a := range env.Data {
		out = append(out, a.Code)
	}
	return out
}

func TestPublicAppsRespectRoles(t *testing.T) {
	r := newTestRouter(t)

	w := do(r, http.MethodGet, "/api/portal/apps", "", "")
	if w.Code != http.StatusOK || strings.Join(appCodes(t, w), ",") != "my-plan-step" {
		t.Fatalf("anonymous list: %d %s", w.Code, w.Body.String())
	}
	w = do(r, http.MethodGet, "/api/portal/apps", "sid-admin", "")
	if strings.Join(appCodes(t, w), ",") != "my-plan-step,ops" {
		t.Fatalf("admin list: %s", w.Body.String())
	}
}

func TestAdminEndpointsRequireAdminRole(t *testing.T) {
	r := newTestRouter(t)

	if w := do(r, http.MethodGet, "/api/portal/admin/apps", "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous admin: expected 401, got %d", w.Code)
	}
	if w := do(r, http.MethodGet, "/api/portal/admin/apps", "sid-user", ""); w.Code != http.StatusForbidden {
		t.Fatalf("non-admin: expected 403, got %d", w.Code)
	}
	if w := do(r, http.MethodGet, "/api/portal/admin/apps", "sid-admin", ""); w.Code != http.StatusOK {
		t.Fatalf("admin: expected 200, got %d", w.Code)
	}
}

func TestAdminCRUD(t *testing.T) {
	r := newTestRouter(t)
	const admin = "sid-admin"

	w := do(r, http.MethodPost, "/api/portal/admin/apps", admin,
		`{"code":"notes","name":"随手记","entryUrl":"https://evil.com/"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("evil entry should be 400, got %d %s", w.Code, w.Body.String())
	}

	w = do(r, http.MethodPost, "/api/portal/admin/apps", admin,
		`{"code":"notes","name":"随手记","entryUrl":"/notes/","badge":"NEW","sortOrder":5}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var created struct {
		Data model.PortalApp `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	id := created.Data.ID

	if w := do(r, http.MethodPost, "/api/portal/admin/apps", admin,
		`{"code":"notes","name":"dup","entryUrl":"/notes/"}`); w.Code != http.StatusConflict {
		t.Fatalf("duplicate code should be 409, got %d", w.Code)
	}

	idPath := "/api/portal/admin/apps/" + jsonNum(id)
	if w := do(r, http.MethodPatch, idPath+"/status", admin, `{"status":"maintenance"}`); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"status":"maintenance"`) {
		t.Fatalf("status: %d %s", w.Code, w.Body.String())
	}

	if w := do(r, http.MethodPut, "/api/portal/admin/apps/sort", admin,
		`{"items":[{"id":`+jsonNum(id)+`,"sortOrder":0}]}`); w.Code != http.StatusOK {
		t.Fatalf("sort: %d %s", w.Code, w.Body.String())
	}

	if w := do(r, http.MethodPut, idPath, admin,
		`{"code":"notes","name":"随手记 2","entryUrl":"/notes/"}`); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "随手记 2") {
		t.Fatalf("update: %d %s", w.Code, w.Body.String())
	}

	if w := do(r, http.MethodDelete, idPath, admin, ""); w.Code != http.StatusOK {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := do(r, http.MethodDelete, idPath, admin, ""); w.Code != http.StatusNotFound {
		t.Fatalf("second delete should be 404, got %d", w.Code)
	}
}

func TestRoutesMatchOpenAPI(t *testing.T) {
	apicontract.AssertMatches(t, newTestRouter(t), openapi.Portal, "/api/portal/")
}

func jsonNum(id uint64) string {
	b, _ := json.Marshal(id)
	return string(b)
}
