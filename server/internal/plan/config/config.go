package config

import (
	"fmt"
	"strings"
	"time"

	pkgconfig "website/server/pkg/config"
	"website/server/pkg/database"
	"website/server/pkg/security"
	"website/server/pkg/ssoauth"
)

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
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

type Config struct {
	Server     ServerConfig         `yaml:"server"`
	MySQL      database.MySQLConfig `yaml:"mysql"`
	Upload     UploadConfig         `yaml:"upload"`
	TencentMap TencentMapConfig     `yaml:"tencent_map"`
	App        AppConfig            `yaml:"app"`
	SSO        ssoauth.FileConfig   `yaml:"sso"`
	Security   security.FileConfig  `yaml:"security"`
}

func Load(path string) (*Config, error) {
	sso := ssoauth.DefaultFileConfig()
	sso.DevNickname = "远行者手账"

	cfg := &Config{
		Server: ServerConfig{Port: 8081, Mode: "debug"},
		MySQL:  database.DefaultMySQLConfig("my_plan_step"),
		Upload: UploadConfig{
			MaxMB: 5,
			COS: TencentCOSConfig{
				KeyPrefix: "plan/covers",
				Timeout:   "15s",
			},
		},
		App: AppConfig{SeedDemoData: true},
		SSO: sso,
		Security: security.FileConfig{
			RootDomain: "local.test",
			BaseURL:    "https://www.local.test",
			AllowedOrigins: []string{
				"https://www.local.test",
				"https://sso.local.test",
				"http://localhost:5174",
				"http://127.0.0.1:5174",
			},
		},
	}

	if err := pkgconfig.LoadYAML(path, cfg); err != nil {
		return nil, err
	}

	if cfg.Server.Port <= 0 {
		cfg.Server.Port = 8081
	}
	cfg.Server.Mode = pkgconfig.String(cfg.Server.Mode, "debug")
	if cfg.Upload.MaxMB <= 0 {
		cfg.Upload.MaxMB = 5
	}
	cfg.Upload.COS.KeyPrefix = pkgconfig.String(cfg.Upload.COS.KeyPrefix, "plan/covers")
	cfg.SSO.Mode = pkgconfig.String(cfg.SSO.Mode, ssoauth.ModeVerify)
	cfg.SSO.CookieName = pkgconfig.String(cfg.SSO.CookieName, "gd_sid")

	return cfg, nil
}

func (c *Config) ListenAddr() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}

func (c *Config) IsRelease() bool {
	return strings.EqualFold(c.Server.Mode, "release")
}

func (c *Config) MaxUploadBytes() int64 {
	return int64(c.Upload.MaxMB) << 20
}

func (c *Config) UploadTimeout() time.Duration {
	return pkgconfig.Duration(c.Upload.COS.Timeout, 15*time.Second)
}

func (c *Config) SSOAuthConfig() ssoauth.Config {
	return c.SSO.ToConfig()
}

func (c *Config) CORSConfig() security.CORSConfig {
	return c.Security.CORS(c.IsRelease())
}
