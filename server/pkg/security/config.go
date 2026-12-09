package security

// FileConfig 是各服务 YAML 中 `security:` 配置段的统一结构。
type FileConfig struct {
	RootDomain      string   `yaml:"root_domain"`
	BaseURL         string   `yaml:"base_url"`
	AllowedOrigins  []string `yaml:"allowed_origins"`
	AllowHTTPOrigin *bool    `yaml:"allow_http_origin"`
}

// CORS 转换为 CORSAndCSRF 中间件配置。
// allow_http_origin 未显式配置时，非 release 模式允许 http Origin（便于本地 Vite 开发）。
func (f FileConfig) CORS(releaseMode bool) CORSConfig {
	allowHTTP := !releaseMode
	if f.AllowHTTPOrigin != nil {
		allowHTTP = *f.AllowHTTPOrigin
	}
	return CORSConfig{
		RootDomain:        f.RootDomain,
		BaseURL:           f.BaseURL,
		AllowedOrigins:    f.AllowedOrigins,
		AllowHTTPOrigin:   allowHTTP,
		APIPathPrefix:     "/api/",
		RequireCSRFHeader: true,
	}
}
