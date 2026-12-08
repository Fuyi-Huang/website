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
	if cfg.Upload.COS.BucketURL == "" || cfg.Upload.COS.CDNBaseURL != "https://cdn.example.com" || cfg.Upload.COS.KeyPrefix != "plan/covers" {
		t.Fatalf("unexpected upload cos config: %+v", cfg.Upload.COS)
	}
	if cfg.UploadTimeout() != 15*time.Second {
		t.Fatalf("expected upload timeout 15s, got %v", cfg.UploadTimeout())
	}
}
