// Package ssomigrations 内嵌 Guard-Dog SSO 的版本化迁移文件，供 pkg/migrate.Up 使用。
package ssomigrations

import "embed"

//go:embed *.sql
var FS embed.FS
