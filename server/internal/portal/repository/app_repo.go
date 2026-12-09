package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"website/server/internal/portal/config"
	"website/server/internal/portal/dto"
	"website/server/internal/portal/model"
	"website/server/internal/portal/service"
	portalmigrations "website/server/migrations/portal"
	"website/server/pkg/database"
	"website/server/pkg/migrate"
)

// InitMySQL 连接门户数据库并按配置执行版本化迁移。
func InitMySQL(ctx context.Context, cfg *config.Config) (*gorm.DB, error) {
	db, err := database.OpenGorm(ctx, cfg.MySQL, cfg.Server.Mode == "debug")
	if err != nil {
		return nil, err
	}
	if cfg.MySQL.ShouldAutoMigrate() {
		sqlDB, err := db.DB()
		if err != nil {
			return nil, fmt.Errorf("get underlying sql.DB: %w", err)
		}
		if err := migrate.Up(ctx, sqlDB, portalmigrations.FS); err != nil {
			return nil, err
		}
	}
	return db, nil
}

type GormAppRepository struct {
	db *gorm.DB
}

var _ service.AppRepository = (*GormAppRepository)(nil)

func NewAppRepository(db *gorm.DB) *GormAppRepository {
	return &GormAppRepository{db: db}
}

func (r *GormAppRepository) List(ctx context.Context) ([]model.PortalApp, error) {
	var apps []model.PortalApp
	err := r.db.WithContext(ctx).Order("sort_order ASC, id ASC").Find(&apps).Error
	return apps, err
}

func (r *GormAppRepository) Get(ctx context.Context, id uint64) (*model.PortalApp, error) {
	var app model.PortalApp
	err := r.db.WithContext(ctx).First(&app, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, service.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *GormAppRepository) Create(ctx context.Context, app *model.PortalApp) error {
	if err := r.db.WithContext(ctx).Create(app).Error; err != nil {
		if database.IsDuplicateKey(err) {
			return service.ErrConflict
		}
		return err
	}
	return nil
}

func (r *GormAppRepository) Update(ctx context.Context, app *model.PortalApp) error {
	res := r.db.WithContext(ctx).Model(&model.PortalApp{ID: app.ID}).Select(
		"code", "name", "description", "icon", "cover_url", "entry_url",
		"open_mode", "status", "visible_roles", "badge", "sort_order",
	).Updates(app)
	if res.Error != nil {
		if database.IsDuplicateKey(res.Error) {
			return service.ErrConflict
		}
		return res.Error
	}
	return nil
}

func (r *GormAppRepository) UpdateStatus(ctx context.Context, id uint64, status string) error {
	res := r.db.WithContext(ctx).Model(&model.PortalApp{}).Where("id = ?", id).Update("status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		if _, err := r.Get(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (r *GormAppRepository) UpdateSort(ctx context.Context, items []dto.SortItem) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, it := range items {
			if err := tx.Model(&model.PortalApp{}).Where("id = ?", it.ID).Update("sort_order", it.SortOrder).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *GormAppRepository) Delete(ctx context.Context, id uint64) error {
	res := r.db.WithContext(ctx).Delete(&model.PortalApp{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return service.ErrNotFound
	}
	return nil
}
