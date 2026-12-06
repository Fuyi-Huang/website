package model

import "time"

type VisitedPlace struct {
	ID               string      `gorm:"type:varchar(48);primaryKey" json:"id"`
	UserID           uint64      `gorm:"column:user_id;not null;default:1;index:idx_visited_user_date;index:idx_visited_user_continent" json:"-"`
	City             string      `gorm:"type:varchar(64);not null" json:"city"`
	Country          string      `gorm:"type:varchar(64);not null" json:"country"`
	CountryCode      string      `gorm:"type:varchar(8);not null;default:''" json:"countryCode"`
	Continent        string      `gorm:"type:varchar(16);not null;index:idx_visited_user_continent" json:"continent"`
	Lat              float64     `gorm:"type:double;not null" json:"lat"`
	Lng              float64     `gorm:"type:double;not null" json:"lng"`
	StartDate        string      `gorm:"type:char(10);not null;index:idx_visited_user_date" json:"startDate"`
	EndDate          string      `gorm:"type:char(10);not null" json:"endDate"`
	Days             int         `gorm:"not null;default:1" json:"days"`
	Rating           int         `gorm:"type:tinyint;not null;default:5" json:"rating"`
	Companions       string      `gorm:"type:varchar(64);not null;default:''" json:"companions"`
	BudgetSpent      *int        `gorm:"type:int" json:"budgetSpent,omitempty"`
	CoverImage       string      `gorm:"type:varchar(512);not null;default:''" json:"coverImage"`
	FallbackGradient string      `gorm:"type:varchar(255);not null;default:''" json:"fallbackGradient"`
	ArtworkTheme     string      `gorm:"type:varchar(32);not null;default:'dali'" json:"artworkTheme,omitempty"`
	Tags             StringSlice `gorm:"type:json;not null" json:"tags"`
	Summary          string      `gorm:"type:varchar(512);not null;default:''" json:"summary"`
	Journal          string      `gorm:"type:text;not null" json:"journal"`
	Highlights       StringSlice `gorm:"type:json;not null" json:"highlights"`
	FavoriteFood     *string     `gorm:"type:varchar(255)" json:"favoriteFood,omitempty"`
	CreatedAt        time.Time   `json:"-"`
	UpdatedAt        time.Time   `json:"-"`
}

func (VisitedPlace) TableName() string {
	return "visited_places"
}
