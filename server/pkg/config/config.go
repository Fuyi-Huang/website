// Package config 提供所有后端服务共用的 YAML 配置加载能力。
//
// 支持在 YAML 中引用环境变量：
//
//	password: "${MYSQL_PASSWORD}"          // 未设置时为空字符串
//	password: "${MYSQL_PASSWORD:-root}"    // 未设置或为空时使用默认值 root
//
// 推荐容器 / 生产环境通过环境变量注入密钥，YAML 模板中只保留占位符。
package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var envPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(:-([^}]*))?\}`)

// ExpandEnv 将 ${VAR} 与 ${VAR:-default} 替换为对应环境变量的值。
func ExpandEnv(raw string) string {
	return envPattern.ReplaceAllStringFunc(raw, func(m string) string {
		parts := envPattern.FindStringSubmatch(m)
		val, ok := os.LookupEnv(parts[1])
		if (!ok || val == "") && parts[2] != "" {
			return parts[3]
		}
		return val
	})
}

// LoadYAML 读取 path 指向的 YAML 文件，展开环境变量后解码到 out。
// out 中预先设置的字段会作为默认值保留（YAML 未声明的字段不会被覆盖）。
func LoadYAML(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config file %q: %w", path, err)
	}
	return ParseYAML(data, out)
}

// ParseYAML 与 LoadYAML 相同，但直接接收 YAML 字节内容，便于单元测试。
func ParseYAML(data []byte, out any) error {
	if err := yaml.Unmarshal([]byte(ExpandEnv(string(data))), out); err != nil {
		return fmt.Errorf("parse yaml config: %w", err)
	}
	return nil
}

// Duration 解析形如 "5s" / "15m" 的时长字符串，为空或非法时返回 fallback。
func Duration(raw string, fallback time.Duration) time.Duration {
	d, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

// String 返回去除首尾空白后的 val，为空时返回 fallback。
func String(val, fallback string) string {
	if s := strings.TrimSpace(val); s != "" {
		return s
	}
	return fallback
}
