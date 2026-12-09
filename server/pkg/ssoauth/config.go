package ssoauth

import (
	"strings"
	"time"
)

// FileConfig 是各业务服务 YAML 中 `sso:` 配置段的统一结构。
type FileConfig struct {
	Mode              string `yaml:"mode"`
	BaseURL           string `yaml:"base_url"`
	VerifyURL         string `yaml:"verify_url"`
	InternalAuthToken string `yaml:"internal_auth_token"`
	CookieName        string `yaml:"cookie_name"`
	CacheTTL          string `yaml:"cache_ttl"`
	Timeout           string `yaml:"timeout"`
	DevUserID         uint64 `yaml:"dev_user_id"`
	DevUsername       string `yaml:"dev_username"`
	DevNickname       string `yaml:"dev_nickname"`
	// DevRoles 仅在 mode=disabled 时生效，例如 ["user","admin"] 便于本地调试管理端。
	DevRoles []string `yaml:"dev_roles"`
}

// DefaultFileConfig 返回本地开发默认值。
func DefaultFileConfig() FileConfig {
	return FileConfig{
		Mode:       ModeVerify,
		BaseURL:    "https://sso.local.test",
		VerifyURL:  "http://127.0.0.1:8080/internal/auth/verify",
		CookieName: "gd_sid",
		CacheTTL:   "5s",
		Timeout:    "3s",
	}
}

// ToConfig 转换为 NewAuthenticator 所需的运行时配置。
func (f FileConfig) ToConfig() Config {
	cacheTTL, _ := time.ParseDuration(strings.TrimSpace(f.CacheTTL))
	timeout, _ := time.ParseDuration(strings.TrimSpace(f.Timeout))
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	return Config{
		Mode:              f.Mode,
		SSOBaseURL:        f.BaseURL,
		VerifyURL:         f.VerifyURL,
		InternalAuthToken: f.InternalAuthToken,
		CookieName:        f.CookieName,
		CacheTTL:          cacheTTL,
		Timeout:           timeout,
		DevUserID:         f.DevUserID,
		DevUsername:       f.DevUsername,
		DevNickname:       f.DevNickname,
		DevRoles:          f.DevRoles,
	}
}
