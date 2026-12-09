package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"website/server/internal/plan/config"
	planmigrations "website/server/migrations/plan"
	"website/server/pkg/database"
	"website/server/pkg/migrate"
)

func InitMySQL(ctx context.Context, cfg *config.Config) (*gorm.DB, error) {
	db, err := database.OpenGorm(ctx, cfg.MySQL, cfg.Server.Mode == "debug")
	if err != nil {
		return nil, err
	}
	if cfg.MySQL.ShouldAutoMigrate() {
		if err := Migrate(ctx, db); err != nil {
			return nil, err
		}
	}
	return db, nil
}

// Migrate applies versioned migrations from server/migrations/plan.
func Migrate(ctx context.Context, db *gorm.DB) error {
	// Databases created by the pre-multi-user version used `user_profiles.id`; rename before the baseline runs.
	if db.Migrator().HasTable("user_profiles") &&
		db.Migrator().HasColumn("user_profiles", "id") &&
		!db.Migrator().HasColumn("user_profiles", "user_id") {
		if err := db.Exec("ALTER TABLE `user_profiles` CHANGE COLUMN `id` `user_id` BIGINT UNSIGNED NOT NULL").Error; err != nil {
			return fmt.Errorf("upgrade user_profiles.id to user_id: %w", err)
		}
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get underlying sql.DB: %w", err)
	}
	return migrate.Up(ctx, sqlDB, planmigrations.FS)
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
