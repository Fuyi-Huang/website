package security

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"website/server/pkg/response"
)

// CORSConfig configures cross-subdomain CORS and CSRF defense shared across services.
type CORSConfig struct {
	RootDomain        string
	BaseURL           string
	AllowedOrigins    []string
	AllowHTTPOrigin   bool
	APIPathPrefix     string // defaults to "/api/"
	RequireCSRFHeader bool   // defaults to true when enabled via NewCORSConfig or explicit setting
}

// SecurityHeaders adds standard defensive HTTP headers to all responses.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

// CORSAndCSRF enforces strict Origin allowlist for cross-subdomain credentials and CSRF protection
// on state-changing API requests (POST/PUT/PATCH/DELETE).
func CORSAndCSRF(cfg CORSConfig) gin.HandlerFunc {
	allowedOrigins := make(map[string]struct{}, len(cfg.AllowedOrigins)+1)
	for _, o := range cfg.AllowedOrigins {
		norm := strings.ToLower(strings.TrimRight(strings.TrimSpace(o), "/"))
		if norm != "" {
			allowedOrigins[norm] = struct{}{}
		}
	}
	if base := strings.ToLower(strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")); base != "" {
		allowedOrigins[base] = struct{}{}
	}
	rootDomain := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(cfg.RootDomain), "."))
	apiPrefix := cfg.APIPathPrefix
	if apiPrefix == "" {
		apiPrefix = "/api/"
	}

	isAllowedOrigin := func(origin string) bool {
		norm := strings.ToLower(strings.TrimRight(strings.TrimSpace(origin), "/"))
		if norm == "" {
			return false
		}
		if _, ok := allowedOrigins[norm]; ok {
			return true
		}
		u, err := url.Parse(norm)
		if err != nil {
			return false
		}
		if u.Scheme != "https" && !(cfg.AllowHTTPOrigin && u.Scheme == "http") {
			return false
		}
		h := strings.ToLower(u.Hostname())
		return rootDomain != "" && (h == rootDomain || strings.HasSuffix(h, "."+rootDomain))
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && isAllowedOrigin(origin) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, X-Requested-With, X-CSRF-Token")
			c.Header("Access-Control-Max-Age", "600")
		}

		if c.Request.Method == http.MethodOptions {
			if origin != "" && !isAllowedOrigin(origin) {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		if strings.HasPrefix(c.Request.URL.Path, apiPrefix) && isMutatingMethod(c.Request.Method) {
			source := origin
			if source == "" {
				if ref := c.GetHeader("Referer"); ref != "" {
					if u, err := url.Parse(ref); err == nil {
						source = u.Scheme + "://" + u.Host
					}
				}
			}
			if source == "" || !isAllowedOrigin(source) {
				response.Abort(c, http.StatusForbidden, "FORBIDDEN_ORIGIN", "非法的请求来源")
				return
			}
			if cfg.RequireCSRFHeader && c.GetHeader("X-Requested-With") == "" && c.GetHeader("X-CSRF-Token") == "" {
				response.Abort(c, http.StatusForbidden, "MISSING_CSRF_HEADER", "缺少防跨站校验请求头")
				return
			}
		}

		c.Next()
	}
}

// InternalOnly restricts /internal/* endpoints either by a shared X-Internal-Token
// (when configured) or by private/loopback source IP addresses.
func InternalOnly(sharedToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if sharedToken != "" {
			got := c.GetHeader("X-Internal-Token")
			if subtle.ConstantTimeCompare([]byte(got), []byte(sharedToken)) != 1 {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.Next()
			return
		}

		host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
		if err != nil {
			host = c.Request.RemoteAddr
		}
		ip := net.ParseIP(host)
		if ip == nil || (!ip.IsLoopback() && !ip.IsPrivate()) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}
}

func isMutatingMethod(m string) bool {
	switch m {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}
