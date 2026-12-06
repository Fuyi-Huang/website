package model

import "time"

type UserProfile struct {
	UserID           uint64    `gorm:"column:user_id;primaryKey;autoIncrement:false" json:"userId"`
	Name             string    `gorm:"type:varchar(64);not null;default:'远行者手账'" json:"name"`
	Tagline          string    `gorm:"type:varchar(255);not null;default:''" json:"tagline"`
	HomeCity         string    `gorm:"type:varchar(64);not null;default:'上海'" json:"homeCity"`
	HomeLat          float64   `gorm:"type:double;not null;default:31.2304" json:"homeLat"`
	HomeLng          float64   `gorm:"type:double;not null;default:121.4737" json:"homeLng"`
	AnnualGoalCities int       `gorm:"not null;default:6" json:"annualGoalCities"`
	UpdatedAt        time.Time `json:"-"`
}

func (UserProfile) TableName() string {
	return "user_profiles"
}
