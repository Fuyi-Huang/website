// Package database 提供所有后端服务共用的 MySQL 连接配置与连接池初始化。
//
// 每个微服务使用独立的 database（如 guard_dog_sso / my_plan_step / website_portal），
// 但连接参数、连接池默认值、健康检查方式保持一致。
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// MySQLConfig 是各服务 YAML 中 `mysql:` 配置段的统一结构。
// 设置 DSN 时直接使用 DSN，忽略 Host/Port/User/Password/Database。
type MySQLConfig struct {
	Host               string `yaml:"host"`
	Port               int    `yaml:"port"`
	User               string `yaml:"user"`
	Password           string `yaml:"password"`
	Database           string `yaml:"database"`
	DSN                string `yaml:"dsn"`
	MaxOpenConns       int    `yaml:"max_open_conns"`
	MaxIdleConns       int    `yaml:"max_idle_conns"`
	ConnMaxLifetimeMin int    `yaml:"conn_max_lifetime_min"`
	// AutoMigrate 为 true 时服务启动自动执行 pkg/migrate.Up。
	AutoMigrate *bool `yaml:"auto_migrate"`
}

// DefaultMySQLConfig 返回本地开发默认值，服务在解析 YAML 前用它预填配置。
func DefaultMySQLConfig(database string) MySQLConfig {
	return MySQLConfig{
		Host:               "127.0.0.1",
		Port:               3306,
		User:               "root",
		Database:           database,
		MaxOpenConns:       20,
		MaxIdleConns:       5,
		ConnMaxLifetimeMin: 30,
	}
}

// ShouldAutoMigrate 未显式配置时默认开启。
func (c MySQLConfig) ShouldAutoMigrate() bool {
	return c.AutoMigrate == nil || *c.AutoMigrate
}

// DSNString 返回最终连接串，统一 utf8mb4 + parseTime。
func (c MySQLConfig) DSNString() string {
	if dsn := strings.TrimSpace(c.DSN); dsn != "" {
		return dsn
	}
	cfg := mysql.NewConfig()
	cfg.User = c.User
	cfg.Passwd = c.Password
	cfg.Net = "tcp"
	cfg.Addr = fmt.Sprintf("%s:%d", c.Host, c.Port)
	cfg.DBName = c.Database
	cfg.ParseTime = true
	cfg.Loc = time.Local
	cfg.Params = map[string]string{"charset": "utf8mb4"}
	return cfg.FormatDSN()
}

func (c MySQLConfig) applyPool(db *sql.DB) {
	maxOpen, maxIdle, lifetime := c.MaxOpenConns, c.MaxIdleConns, c.ConnMaxLifetimeMin
	if maxOpen <= 0 {
		maxOpen = 20
	}
	if maxIdle <= 0 {
		maxIdle = 5
	}
	if lifetime <= 0 {
		lifetime = 30
	}
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(time.Duration(lifetime) * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
}

// OpenSQL 打开原生 *sql.DB 并完成连接池设置与 Ping 校验。
func OpenSQL(ctx context.Context, c MySQLConfig) (*sql.DB, error) {
	db, err := sql.Open("mysql", c.DSNString())
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	c.applyPool(db)
	if err := ping(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// OpenGorm 打开 GORM 连接，debug 为 true 时输出 SQL 日志。
func OpenGorm(ctx context.Context, c MySQLConfig, debug bool) (*gorm.DB, error) {
	level := logger.Warn
	if debug {
		level = logger.Info
	}
	db, err := gorm.Open(gormmysql.Open(c.DSNString()), &gorm.Config{
		Logger: logger.Default.LogMode(level),
	})
	if err != nil {
		return nil, fmt.Errorf("connect mysql: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get underlying sql.DB: %w", err)
	}
	c.applyPool(sqlDB)
	if err := ping(ctx, sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}

func ping(ctx context.Context, db *sql.DB) error {
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		return fmt.Errorf("ping mysql: %w", err)
	}
	return nil
}

// IsDuplicateKey 判断是否为 MySQL 唯一键冲突（1062）。
func IsDuplicateKey(err error) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == 1062
}
