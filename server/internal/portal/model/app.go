package model

import (
	"time"

	"website/server/pkg/database"
)

const (
	StatusOnline      = "online"
	StatusMaintenance = "maintenance"
	StatusComingSoon  = "coming_soon"
	StatusOffline     = "offline"

	OpenModeSelf  = "self"
	OpenModeBlank = "blank"
)

// PortalApp 是门户首页展示的一个子系统入口。
type PortalApp struct {
	ID           uint64               `gorm:"primaryKey" json:"id"`
	Code         string               `gorm:"type:varchar(64);not null;uniqueIndex:uk_portal_apps_code" json:"code"`
	Name         string               `gorm:"type:varchar(64);not null" json:"name"`
	Description  string               `gorm:"type:varchar(255);not null;default:''" json:"description"`
	Icon         string               `gorm:"type:varchar(64);not null;default:'app-window'" json:"icon"`
	CoverURL     string               `gorm:"column:cover_url;type:varchar(512);not null;default:''" json:"coverUrl"`
	EntryURL     string               `gorm:"column:entry_url;type:varchar(512);not null" json:"entryUrl"`
	OpenMode     string               `gorm:"type:varchar(16);not null;default:'self'" json:"openMode"`
	Status       string               `gorm:"type:varchar(16);not null;default:'online'" json:"status"`
	VisibleRoles database.StringSlice `gorm:"type:json;not null" json:"visibleRoles"`
	Badge        string               `gorm:"type:varchar(16);not null;default:''" json:"badge"`
	SortOrder    int                  `gorm:"not null;default:0" json:"sortOrder"`
	CreatedAt    time.Time            `json:"createdAt"`
	UpdatedAt    time.Time            `json:"updatedAt"`
}

func (PortalApp) TableName() string {
	return "portal_apps"
}

// VisibleTo 判断 roles 对应的用户是否可在首页看到该入口。
func (a *PortalApp) VisibleTo(roles []string) bool {
	if a.Status == StatusOffline {
		return false
	}
	if len(a.VisibleRoles) == 0 {
		return true
	}
	for _, need := range a.VisibleRoles {
		for _, have := range roles {
			if need == have {
				return true
			}
		}
	}
	return false
}
