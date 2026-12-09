// Package migrate 基于 goose 为所有服务提供统一的版本化数据库迁移。
//
// 约定：
//   - 迁移文件放在 server/migrations/<service>/，命名 NNNNN_描述.sql（如 00002_add_badge.sql）；
//   - 每个文件包含 `-- +goose Up` 段（可选 `-- +goose Down` 段）；
//   - 同目录下 embed.go 通过 //go:embed *.sql 暴露 FS，服务启动时调用 Up 执行；
//   - 已发布的迁移文件禁止修改，只能追加新版本。
package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log"

	"github.com/pressly/goose/v3"
)

// Up 将 fsys 中尚未执行的迁移按版本号顺序应用到 db，版本记录保存在 goose_db_version 表。
func Up(ctx context.Context, db *sql.DB, fsys fs.FS) error {
	provider, err := goose.NewProvider(goose.DialectMySQL, db, fsys)
	if err != nil {
		return fmt.Errorf("init migration provider: %w", err)
	}
	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	for _, r := range results {
		log.Printf("[migrate] applied %s (%s)", r.Source.Path, r.Duration)
	}
	return nil
}

// Version 返回当前数据库已应用的最高迁移版本号。
func Version(ctx context.Context, db *sql.DB, fsys fs.FS) (int64, error) {
	provider, err := goose.NewProvider(goose.DialectMySQL, db, fsys)
	if err != nil {
		return 0, fmt.Errorf("init migration provider: %w", err)
	}
	return provider.GetDBVersion(ctx)
}
