package model

import "time"

type TravelPlan struct {
	ID               string              `gorm:"type:varchar(48);primaryKey" json:"id"`
	UserID           uint64              `gorm:"column:user_id;not null;default:1;index:idx_plans_user_status;index:idx_plans_user_date" json:"-"`
	Title            string              `gorm:"type:varchar(128);not null" json:"title"`
	City             string              `gorm:"type:varchar(64);not null" json:"city"`
	Country          string              `gorm:"type:varchar(64);not null" json:"country"`
	CountryCode      string              `gorm:"type:varchar(8);not null;default:''" json:"countryCode"`
	Continent        string              `gorm:"type:varchar(16);not null" json:"continent"`
	Lat              float64             `gorm:"type:double;not null" json:"lat"`
	Lng              float64             `gorm:"type:double;not null" json:"lng"`
	Status           string              `gorm:"type:varchar(16);not null;default:'planning';index:idx_plans_user_status" json:"status"`
	TargetDate       *string             `gorm:"type:char(10);index:idx_plans_user_date" json:"targetDate,omitempty"`
	TargetSeason     string              `gorm:"type:varchar(64);not null;default:''" json:"targetSeason"`
	EstimatedDays    int                 `gorm:"not null;default:5" json:"estimatedDays"`
	EstimatedBudget  int                 `gorm:"not null;default:5000" json:"estimatedBudget"`
	CoverImage       string              `gorm:"type:varchar(512);not null;default:''" json:"coverImage"`
	FallbackGradient string              `gorm:"type:varchar(255);not null;default:''" json:"fallbackGradient"`
	ArtworkTheme     string              `gorm:"type:varchar(32);not null;default:'alps'" json:"artworkTheme,omitempty"`
	Tags             StringSlice         `gorm:"type:json;not null" json:"tags"`
	Notes            string              `gorm:"type:text;not null" json:"notes"`
	Checklist        []PlanChecklistItem `gorm:"foreignKey:PlanID;constraint:OnDelete:CASCADE" json:"checklist"`
	Itinerary        []PlanItinerary     `gorm:"foreignKey:PlanID;constraint:OnDelete:CASCADE" json:"itinerary"`
	CreatedAt        time.Time           `json:"-"`
	UpdatedAt        time.Time           `json:"-"`
}

func (TravelPlan) TableName() string {
	return "travel_plans"
}

type PlanChecklistItem struct {
	ID        string `gorm:"type:varchar(48);primaryKey" json:"id"`
	PlanID    string `gorm:"type:varchar(48);not null;index:idx_checklist_plan_id" json:"-"`
	Text      string `gorm:"type:varchar(255);not null" json:"text"`
	Done      bool   `gorm:"not null;default:false" json:"done"`
	SortOrder int    `gorm:"not null;default:0" json:"-"`
}

func (PlanChecklistItem) TableName() string {
	return "plan_checklist_items"
}

type PlanItinerary struct {
	ID         string      `gorm:"type:varchar(48);primaryKey" json:"id"`
	PlanID     string      `gorm:"type:varchar(48);not null;index:idx_itinerary_plan_day" json:"-"`
	Day        int         `gorm:"not null;index:idx_itinerary_plan_day" json:"day"`
	Title      string      `gorm:"type:varchar(128);not null" json:"title"`
	Activities StringSlice `gorm:"type:json;not null" json:"activities"`
}

func (PlanItinerary) TableName() string {
	return "plan_itineraries"
}
