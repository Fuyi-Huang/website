package ssoauth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"website/server/pkg/response"
)

const contextKeyIdentity = "sso_identity"

// Mode determines how a downstream business service authenticates requests with Guard-Dog SSO.
const (
	ModeVerify   = "verify"   // Call Guard-Dog SSO /internal/auth/verify with Cookie
	ModeGateway  = "gateway"  // Trust X-User-Id / X-Username / X-User-Roles injected by Nginx auth_request
	ModeAuto     = "auto"     // Prefer gateway headers when present, otherwise fall back to verify endpoint
	ModeDisabled = "disabled" // Local offline development only: inject DevUserID
)

// Identity represents the authenticated SSO user attached to Gin context.
type Identity struct {
	UserID     uint64   `json:"user_id"`
	Username   string   `json:"username"`
	Nickname   string   `json:"nickname"`
	Roles      []string `json:"roles"`
	SessionID  string   `json:"session_id,omitempty"`
	AuthMethod string   `json:"auth_method,omitempty"`
}

func (id *Identity) HasRole(role string) bool {
	if id == nil {
		return false
	}
	for _, r := range id.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// DisplayName returns the most readable name for UI defaults.
func (id *Identity) DisplayName() string {
	if id == nil {
		return ""
	}
	if n := strings.TrimSpace(id.Nickname); n != "" {
		return n
	}
	if u := strings.TrimSpace(id.Username); u != "" {
		return u
	}
	return fmt.Sprintf("用户 #%d", id.UserID)
}

// Config configures the reusable SSO authentication middleware for downstream services.
type Config struct {
	Mode              string        // verify | gateway | auto | disabled
	SSOBaseURL        string        // Public SSO base URL, e.g. https://sso.local.test
	VerifyURL         string        // Internal verify endpoint, e.g. http://127.0.0.1:8080/internal/auth/verify
	InternalAuthToken string        // Optional shared secret sent/verified via X-Internal-Token
	CookieName        string        // Defaults to "gd_sid"
	CacheTTL          time.Duration // Optional short local cache for verify mode (e.g. 5s)
	Timeout           time.Duration // HTTP timeout for verify call (defaults to 3s)

	// Used only when Mode == ModeDisabled (local offline dev/tests).
	DevUserID   uint64
	DevUsername string
	DevNickname string
	DevRoles    []string
}

type cacheEntry struct {
	identity  *Identity
	expiresAt time.Time
}

type Authenticator struct {
	cfg    Config
	client *http.Client

	mu    sync.RWMutex
	cache map[string]cacheEntry
}

func NewAuthenticator(cfg Config) *Authenticator {
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "" {
		mode = ModeVerify
	}
	cfg.Mode = mode
	cfg.SSOBaseURL = strings.TrimRight(strings.TrimSpace(cfg.SSOBaseURL), "/")
	cfg.VerifyURL = strings.TrimSpace(cfg.VerifyURL)
	if cfg.CookieName == "" {
		cfg.CookieName = "gd_sid"
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 3 * time.Second
	}
	if cfg.DevUserID == 0 {
		cfg.DevUserID = 1
	}
	if cfg.DevUsername == "" {
		cfg.DevUsername = "dev"
	}
	if cfg.DevNickname == "" {
		cfg.DevNickname = "本地开发用户"
	}
	if len(cfg.DevRoles) == 0 {
		cfg.DevRoles = []string{"user"}
	}

	return &Authenticator{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
		cache:  make(map[string]cacheEntry),
	}
}

// LoginURL returns the public SSO login page URL.
func (a *Authenticator) LoginURL() string {
	if a.cfg.SSOBaseURL == "" {
		return "/login"
	}
	return a.cfg.SSOBaseURL + "/login"
}

// SSOBaseURL returns the configured public SSO base URL.
func (a *Authenticator) SSOBaseURL() string {
	return a.cfg.SSOBaseURL
}

// RequireAuth returns a Gin middleware that enforces a valid Guard-Dog SSO session.
func (a *Authenticator) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, err := a.Authenticate(c.Request)
		if err != nil || identity == nil || identity.UserID == 0 {
			response.AbortWithData(c, http.StatusUnauthorized, response.CodeUnauthorized, "请先通过统一认证中心登录", gin.H{
				"login_url":    a.LoginURL(),
				"sso_base_url": a.cfg.SSOBaseURL,
			})
			return
		}
		c.Set(contextKeyIdentity, identity)
		c.Next()
	}
}

// MeHandler returns the current identity in the camelCase shape consumed by @website/auth (useMe).
// Mount it behind RequireAuth: authed.GET("/me", auth.MeHandler()).
func (a *Authenticator) MeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := MustIdentity(c)
		if id == nil {
			response.Unauthorized(c, "未登录")
			return
		}
		response.OK(c, gin.H{
			"userId":     id.UserID,
			"username":   id.Username,
			"nickname":   id.Nickname,
			"roles":      id.Roles,
			"authMethod": id.AuthMethod,
			"ssoBaseUrl": a.cfg.SSOBaseURL,
		})
	}
}

// OptionalAuth attaches the SSO identity when the session is valid but never rejects the request.
// Use it for pages that render differently for anonymous and signed-in users.
func (a *Authenticator) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if identity, err := a.Authenticate(c.Request); err == nil && identity != nil && identity.UserID != 0 {
			c.Set(contextKeyIdentity, identity)
		}
		c.Next()
	}
}

// RequireRole enforces that the authenticated user possesses the specified role.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := MustIdentity(c)
		if id == nil || !id.HasRole(role) {
			response.Abort(c, http.StatusForbidden, response.CodeForbidden, "当前账号缺少所需权限")
			return
		}
		c.Next()
	}
}

// FromContext retrieves the authenticated SSO identity from Gin context.
func FromContext(c *gin.Context) (*Identity, bool) {
	v, ok := c.Get(contextKeyIdentity)
	if !ok {
		return nil, false
	}
	id, ok := v.(*Identity)
	return id, ok && id != nil
}

// MustIdentity returns the Identity from Gin context or nil if absent.
func MustIdentity(c *gin.Context) *Identity {
	id, _ := FromContext(c)
	return id
}

// Authenticate validates the incoming HTTP request according to the configured Mode.
func (a *Authenticator) Authenticate(r *http.Request) (*Identity, error) {
	switch a.cfg.Mode {
	case ModeDisabled:
		return &Identity{
			UserID:     a.cfg.DevUserID,
			Username:   a.cfg.DevUsername,
			Nickname:   a.cfg.DevNickname,
			Roles:      append([]string(nil), a.cfg.DevRoles...),
			AuthMethod: "dev",
		}, nil
	case ModeGateway:
		return a.authenticateFromGatewayHeaders(r)
	case ModeAuto:
		if strings.TrimSpace(r.Header.Get("X-User-Id")) != "" {
			return a.authenticateFromGatewayHeaders(r)
		}
		return a.authenticateViaVerifyEndpoint(r)
	case ModeVerify:
		return a.authenticateViaVerifyEndpoint(r)
	default:
		return nil, fmt.Errorf("unsupported sso auth mode: %q", a.cfg.Mode)
	}
}

func (a *Authenticator) authenticateFromGatewayHeaders(r *http.Request) (*Identity, error) {
	if a.cfg.InternalAuthToken != "" {
		got := r.Header.Get("X-Internal-Token")
		if subtle.ConstantTimeCompare([]byte(got), []byte(a.cfg.InternalAuthToken)) != 1 {
			return nil, errors.New("invalid internal gateway token")
		}
	}

	rawUID := strings.TrimSpace(r.Header.Get("X-User-Id"))
	if rawUID == "" {
		return nil, errors.New("missing X-User-Id header")
	}
	uid, err := strconv.ParseUint(rawUID, 10, 64)
	if err != nil || uid == 0 {
		return nil, errors.New("invalid X-User-Id header")
	}

	var roles []string
	for _, part := range strings.Split(r.Header.Get("X-User-Roles"), ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			roles = append(roles, trimmed)
		}
	}
	if roles == nil {
		roles = []string{}
	}

	return &Identity{
		UserID:     uid,
		Username:   strings.TrimSpace(r.Header.Get("X-Username")),
		Nickname:   strings.TrimSpace(r.Header.Get("X-Nickname")),
		Roles:      roles,
		SessionID:  strings.TrimSpace(r.Header.Get("X-Session-Id")),
		AuthMethod: strings.TrimSpace(r.Header.Get("X-Auth-Method")),
	}, nil
}

func (a *Authenticator) authenticateViaVerifyEndpoint(r *http.Request) (*Identity, error) {
	if a.cfg.VerifyURL == "" {
		return nil, errors.New("sso verify_url is not configured")
	}
	cookie, err := r.Cookie(a.cfg.CookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return nil, errors.New("missing sso session cookie")
	}

	cacheKey := ""
	if a.cfg.CacheTTL > 0 {
		sum := sha256.Sum256([]byte(cookie.Value))
		cacheKey = hex.EncodeToString(sum[:])
		if cached := a.getCached(cacheKey); cached != nil {
			return cached, nil
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), a.cfg.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.VerifyURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", fmt.Sprintf("%s=%s", cookie.Name, cookie.Value))
	if a.cfg.InternalAuthToken != "" {
		req.Header.Set("X-Internal-Token", a.cfg.InternalAuthToken)
	}
	if ua := r.UserAgent(); ua != "" {
		req.Header.Set("User-Agent", ua)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("verify sso session: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sso verify returned status %d", resp.StatusCode)
	}

	var body Identity
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode sso verify response: %w", err)
	}
	if body.UserID == 0 {
		// Fall back to standard response headers if body didn't contain JSON
		if uid, parseErr := strconv.ParseUint(resp.Header.Get("X-User-Id"), 10, 64); parseErr == nil {
			body.UserID = uid
			body.Username = resp.Header.Get("X-Username")
			body.SessionID = resp.Header.Get("X-Session-Id")
			body.AuthMethod = resp.Header.Get("X-Auth-Method")
		}
	}
	if body.UserID == 0 {
		return nil, errors.New("empty user_id from sso verify")
	}
	if body.Roles == nil {
		body.Roles = []string{}
	}

	if cacheKey != "" {
		a.setCached(cacheKey, &body)
	}
	return &body, nil
}

func (a *Authenticator) getCached(key string) *Identity {
	a.mu.RLock()
	entry, ok := a.cache[key]
	a.mu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		return nil
	}
	copyID := *entry.identity
	return &copyID
}

func (a *Authenticator) setCached(key string, id *Identity) {
	copyID := *id
	a.mu.Lock()
	a.cache[key] = cacheEntry{
		identity:  &copyID,
		expiresAt: time.Now().Add(a.cfg.CacheTTL),
	}
	a.mu.Unlock()
}
