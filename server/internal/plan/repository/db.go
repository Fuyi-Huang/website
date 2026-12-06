package repository

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"website/server/internal/plan/config"
	"website/server/internal/plan/model"
)

func InitMySQL(cfg *config.Config) (*gorm.DB, error) {
	logLevel := logger.Warn
	if cfg.Server.Mode == "debug" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(mysql.Open(cfg.MySQLDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("connect mysql: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MySQL.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime())

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	if err := AutoMigrate(db); err != nil {
		return nil, err
	}

	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	// Migrate legacy single-user `user_profiles.id` column to `user_id` if upgrading an existing DB.
	if db.Migrator().HasTable(&model.UserProfile{}) &&
		db.Migrator().HasColumn(&model.UserProfile{}, "id") &&
		!db.Migrator().HasColumn(&model.UserProfile{}, "user_id") {
		if err := db.Exec("ALTER TABLE `user_profiles` CHANGE COLUMN `id` `user_id` BIGINT UNSIGNED NOT NULL").Error; err != nil {
			return fmt.Errorf("upgrade user_profiles.id to user_id: %w", err)
		}
	}

	if err := db.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci").
		AutoMigrate(
			&model.UserProfile{},
			&model.VisitedPlace{},
			&model.TravelPlan{},
			&model.PlanChecklistItem{},
			&model.PlanItinerary{},
		); err != nil {
		return fmt.Errorf("auto migrate tables: %w", err)
	}
	return nil
}

// SeedDemoRecordsForUser creates isolated demo visited places and plans for a given user.
func SeedDemoRecordsForUser(db *gorm.DB, userID uint64) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, place := range DefaultVisitedPlacesForUser(userID) {
			p := place
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		}
		for _, plan := range DefaultTravelPlansForUser(userID) {
			p := plan
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
