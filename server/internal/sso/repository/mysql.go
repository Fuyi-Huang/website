package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	ssomigrations "website/server/migrations/sso"
	"website/server/pkg/database"
	"website/server/pkg/migrate"
)

var (
	ErrNotFound = errors.New("record not found")
	ErrConflict = errors.New("record already exists")
)

func NewMySQL(ctx context.Context, dsn string, autoMigrate bool) (*sql.DB, error) {
	db, err := database.OpenSQL(ctx, database.MySQLConfig{
		DSN:          dsn,
		MaxOpenConns: 50,
		MaxIdleConns: 10,
	})
	if err != nil {
		return nil, err
	}

	if autoMigrate {
		if err := migrate.Up(ctx, db, ssomigrations.FS); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("run migrations: %w", err)
		}
	}
	return db, nil
}

func isMySQLDuplicateErr(err error) bool {
	return database.IsDuplicateKey(err)
}
