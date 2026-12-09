// Package portalmigrations 内嵌门户服务的版本化迁移文件，供 pkg/migrate.Up 使用。
package portalmigrations

import "embed"

//go:embed *.sql
var FS embed.FS
