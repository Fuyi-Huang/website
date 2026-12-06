package config

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadPlanExampleYAML(t *testing.T) {
	path := filepath.Join("..", "..", "..", "configs", "plan.example.yaml")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%s) failed: %v", path, err)
	}
	if cfg.Server.Port != 8081 {
		t.Fatalf("expected default plan port 8081, got %d", cfg.Server.Port)
	}
	ssoCfg := cfg.SSOAuthConfig()
	if ssoCfg.Mode != "verify" || ssoCfg.CookieName != "gd_sid" || ssoCfg.CacheTTL != 5*time.Second {
		t.Fatalf("unexpected sso config: %+v", ssoCfg)
	}
	corsCfg := cfg.CORSConfig()
	if corsCfg.RootDomain != "local.test" || !corsCfg.RequireCSRFHeader {
		t.Fatalf("unexpected cors config: %+v", corsCfg)
	}
}
