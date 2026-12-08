package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"website/server/pkg/security"
	"website/server/pkg/ssoauth"
)

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type MySQLConfig struct {
	Host               string `yaml:"host"`
	Port               int    `yaml:"port"`
	User               string `yaml:"user"`
	Password           string `yaml:"password"`
	Database           string `yaml:"database"`
	DSN                string `yaml:"dsn"`
	MaxOpenConns       int    `yaml:"max_open_conns"`
	MaxIdleConns       int    `yaml:"max_idle_conns"`
	ConnMaxLifetimeMin int    `yaml:"conn_max_lifetime_min"`
}

type TencentCOSConfig struct {
	BucketURL  string `yaml:"bucket_url"`
	CDNBaseURL string `yaml:"cdn_base_url"`
	SecretID   string `yaml:"secret_id"`
	SecretKey  string `yaml:"secret_key"`
	KeyPrefix  string `yaml:"key_prefix"`
	Timeout    string `yaml:"timeout"`
}

type UploadConfig struct {
	MaxMB int              `yaml:"max_mb"`
	COS   TencentCOSConfig `yaml:"cos"`
}

type TencentMapConfig struct {
	Key string `yaml:"key"`
	SK  string `yaml:"sk"`
}

type AppConfig struct {
	SeedDemoData bool `yaml:"seed_demo_data"`
}

type SSOConfig struct {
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
}

type SecurityConfig struct {
	RootDomain      string   `yaml:"root_domain"`
	BaseURL         string   `yaml:"base_url"`
	AllowedOrigins  []string `yaml:"allowed_origins"`
	AllowHTTPOrigin *bool    `yaml:"allow_http_origin"`
}

type Config struct {
	Server     ServerConfig     `yaml:"server"`
	MySQL      MySQLConfig      `yaml:"mysql"`
	Upload     UploadConfig     `yaml:"upload"`
	TencentMap TencentMapConfig `yaml:"tencent_map"`
	App        AppConfig        `yaml:"app"`
	SSO        SSOConfig        `yaml:"sso"`
	Security   SecurityConfig   `yaml:"security"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file %q: %w", path, err)
	}

	cfg := &Config{
		Server: ServerConfig{
			Port: 8081,
			Mode: "debug",
		},
		MySQL: MySQLConfig{
			Host:               "127.0.0.1",
			Port:               3306,
			User:               "root",
			Database:           "my_plan_step",
			MaxOpenConns:       20,
			MaxIdleConns:       5,
			ConnMaxLifetimeMin: 30,
		},
		Upload: UploadConfig{
			MaxMB: 5,
			COS: TencentCOSConfig{
				KeyPrefix: "plan/covers",
				Timeout:   "15s",
			},
		},
		App: AppConfig{
			SeedDemoData: true,
		},
		SSO: SSOConfig{
			Mode:        ssoauth.ModeVerify,
			BaseURL:     "https://sso.local.test",
			VerifyURL:   "http://127.0.0.1:8080/internal/auth/verify",
			CookieName:  "gd_sid",
			CacheTTL:    "5s",
			Timeout:     "3s",
			DevUserID:   1,
			DevUsername: "dev",
			DevNickname: "远行者手账",
		},
		Security: SecurityConfig{
			RootDomain: "local.test",
			BaseURL:    "https://plan.local.test",
			AllowedOrigins: []string{
				"https://plan.local.test",
				"https://sso.local.test",
				"http://localhost:5174",
				"http://127.0.0.1:5174",
			},
		},
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse yaml config %q: %w", path, err)
	}

	if cfg.Server.Port <= 0 {
		cfg.Server.Port = 8081
	}
	if strings.TrimSpace(cfg.Server.Mode) == "" {
		cfg.Server.Mode = "debug"
	}
	if cfg.MySQL.Port <= 0 {
		cfg.MySQL.Port = 3306
	}
	if cfg.MySQL.MaxOpenConns <= 0 {
		cfg.MySQL.MaxOpenConns = 20
	}
	if cfg.MySQL.MaxIdleConns <= 0 {
		cfg.MySQL.MaxIdleConns = 5
	}
	if cfg.MySQL.ConnMaxLifetimeMin <= 0 {
		cfg.MySQL.ConnMaxLifetimeMin = 30
	}
	if cfg.Upload.MaxMB <= 0 {
		cfg.Upload.MaxMB = 5
	}
	if strings.TrimSpace(cfg.Upload.COS.KeyPrefix) == "" {
		cfg.Upload.COS.KeyPrefix = "plan/covers"
	}
	if strings.TrimSpace(cfg.Upload.COS.Timeout) == "" {
		cfg.Upload.COS.Timeout = "15s"
	}
	if strings.TrimSpace(cfg.SSO.Mode) == "" {
		cfg.SSO.Mode = ssoauth.ModeVerify
	}
	if strings.TrimSpace(cfg.SSO.CookieName) == "" {
		cfg.SSO.CookieName = "gd_sid"
	}

	return cfg, nil
}

func (c *Config) ListenAddr() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}

func (c *Config) MySQLDSN() string {
	if dsn := strings.TrimSpace(c.MySQL.DSN); dsn != "" {
		return dsn
	}
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.MySQL.User,
		c.MySQL.Password,
		c.MySQL.Host,
		c.MySQL.Port,
		c.MySQL.Database,
	)
}

func (c *Config) ConnMaxLifetime() time.Duration {
	return time.Duration(c.MySQL.ConnMaxLifetimeMin) * time.Minute
}

func (c *Config) MaxUploadBytes() int64 {
	return int64(c.Upload.MaxMB) << 20
}

func (c *Config) UploadTimeout() time.Duration {
	timeout, _ := time.ParseDuration(strings.TrimSpace(c.Upload.COS.Timeout))
	if timeout <= 0 {
		return 15 * time.Second
	}
	return timeout
}

func (c *Config) SSOAuthConfig() ssoauth.Config {
	cacheTTL, _ := time.ParseDuration(strings.TrimSpace(c.SSO.CacheTTL))
	timeout, _ := time.ParseDuration(strings.TrimSpace(c.SSO.Timeout))
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	return ssoauth.Config{
		Mode:              c.SSO.Mode,
		SSOBaseURL:        c.SSO.BaseURL,
		VerifyURL:         c.SSO.VerifyURL,
		InternalAuthToken: c.SSO.InternalAuthToken,
		CookieName:        c.SSO.CookieName,
		CacheTTL:          cacheTTL,
		Timeout:           timeout,
		DevUserID:         c.SSO.DevUserID,
		DevUsername:       c.SSO.DevUsername,
		DevNickname:       c.SSO.DevNickname,
	}
}

func (c *Config) CORSConfig() security.CORSConfig {
	allowHTTP := c.Server.Mode != "release"
	if c.Security.AllowHTTPOrigin != nil {
		allowHTTP = *c.Security.AllowHTTPOrigin
	}
	return security.CORSConfig{
		RootDomain:        c.Security.RootDomain,
		BaseURL:           c.Security.BaseURL,
		AllowedOrigins:    c.Security.AllowedOrigins,
		AllowHTTPOrigin:   allowHTTP,
		APIPathPrefix:     "/api/",
		RequireCSRFHeader: true,
	}
}
