package config

import (
	"path/filepath"
	"testing"
)

func TestLoadPortalExampleYAML(t *testing.T) {
	t.Setenv("PORTAL_MYSQL_PASSWORD", "from-env")
	cfg, err := Load(filepath.Join("..", "..", "..", "configs", "portal.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Port != 8082 || cfg.MySQL.Database != "website_portal" || !cfg.MySQL.ShouldAutoMigrate() {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.MySQL.Password != "from-env" {
		t.Fatalf("expected password from env, got %q", cfg.MySQL.Password)
	}
	if cfg.Portal.AdminRole != "admin" || cfg.Security.RootDomain != "local.test" {
		t.Fatalf("unexpected portal/security config: %+v %+v", cfg.Portal, cfg.Security)
	}
	if roles := cfg.SSO.ToConfig().DevRoles; len(roles) != 2 || roles[1] != "admin" {
		t.Fatalf("unexpected dev roles: %v", roles)
	}
}
