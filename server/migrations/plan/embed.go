// Package planmigrations 内嵌 MyPlanStep 的版本化迁移文件，供 pkg/migrate.Up 使用。
package planmigrations

import "embed"

//go:embed *.sql
var FS embed.FS
