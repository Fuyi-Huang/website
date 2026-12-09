package config

import (
	"fmt"
	"strings"

	pkgconfig "website/server/pkg/config"
	"website/server/pkg/database"
	"website/server/pkg/security"
	"website/server/pkg/ssoauth"
)

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type PortalConfig struct {
	// AllowedEntryHosts 允许作为外部入口地址的额外域名；security.root_domain 及其子域默认允许。
	AllowedEntryHosts []string `yaml:"allowed_entry_hosts"`
	// AdminRole 访问 /api/portal/admin/* 所需的 SSO 角色。
	AdminRole string `yaml:"admin_role"`
}

type Config struct {
	Server   ServerConfig         `yaml:"server"`
	MySQL    database.MySQLConfig `yaml:"mysql"`
	SSO      ssoauth.FileConfig   `yaml:"sso"`
	Security security.FileConfig  `yaml:"security"`
	Portal   PortalConfig         `yaml:"portal"`
}

func Load(path string) (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{Port: 8082, Mode: "debug"},
		MySQL:  database.DefaultMySQLConfig("website_portal"),
		SSO:    ssoauth.DefaultFileConfig(),
		Security: security.FileConfig{
			RootDomain: "local.test",
			BaseURL:    "https://www.local.test",
			AllowedOrigins: []string{
				"https://www.local.test",
				"http://localhost:5175",
				"http://127.0.0.1:5175",
			},
		},
		Portal: PortalConfig{AdminRole: "admin"},
	}
	if err := pkgconfig.LoadYAML(path, cfg); err != nil {
		return nil, err
	}
	if cfg.Server.Port <= 0 {
		cfg.Server.Port = 8082
	}
	cfg.Server.Mode = pkgconfig.String(cfg.Server.Mode, "debug")
	cfg.Portal.AdminRole = pkgconfig.String(cfg.Portal.AdminRole, "admin")
	return cfg, nil
}

func (c *Config) ListenAddr() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}

func (c *Config) IsRelease() bool {
	return strings.EqualFold(c.Server.Mode, "release")
}
