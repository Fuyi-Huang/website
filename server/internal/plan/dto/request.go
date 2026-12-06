package dto

import "website/server/internal/plan/model"

type UpdateProfileRequest struct {
	Name             string   `json:"name" binding:"required,max=64"`
	Tagline          string   `json:"tagline" binding:"max=255"`
	HomeCity         *string  `json:"homeCity" binding:"omitempty,max=64"`
	HomeLat          *float64 `json:"homeLat"`
	HomeLng          *float64 `json:"homeLng"`
	AnnualGoalCities *int     `json:"annualGoalCities" binding:"omitempty,min=1,max=200"`
}

type UpsertVisitedRequest struct {
	City             string   `json:"city" binding:"required,max=64"`
	Country          string   `json:"country" binding:"required,max=64"`
	CountryCode      string   `json:"countryCode" binding:"max=8"`
	Continent        string   `json:"continent" binding:"required,oneof=亚洲 欧洲 北美洲 大洋洲 非洲 南美洲"`
	Lat              float64  `json:"lat" binding:"gte=-90,lte=90"`
	Lng              float64  `json:"lng" binding:"gte=-180,lte=180"`
	StartDate        string   `json:"startDate" binding:"required,len=10"`
	EndDate          string   `json:"endDate" binding:"omitempty,len=10"`
	Days             int      `json:"days" binding:"required,min=1,max=365"`
	Rating           int      `json:"rating" binding:"required,min=1,max=5"`
	Companions       string   `json:"companions" binding:"max=64"`
	BudgetSpent      *int     `json:"budgetSpent" binding:"omitempty,min=0"`
	CoverImage       string   `json:"coverImage" binding:"max=512"`
	FallbackGradient string   `json:"fallbackGradient" binding:"max=255"`
	ArtworkTheme     string   `json:"artworkTheme" binding:"max=32"`
	Tags             []string `json:"tags"`
	Summary          string   `json:"summary" binding:"max=512"`
	Journal          string   `json:"journal"`
	Highlights       []string `json:"highlights"`
	FavoriteFood     *string  `json:"favoriteFood" binding:"omitempty,max=255"`
}

type ChecklistItemInput struct {
	ID   string `json:"id"`
	Text string `json:"text" binding:"required,max=255"`
	Done bool   `json:"done"`
}

type ItineraryDayInput struct {
	ID         string   `json:"id"`
	Day        int      `json:"day"`
	Title      string   `json:"title" binding:"required,max=128"`
	Activities []string `json:"activities"`
}

type UpsertPlanRequest struct {
	Title            string               `json:"title" binding:"required,max=128"`
	City             string               `json:"city" binding:"required,max=64"`
	Country          string               `json:"country" binding:"required,max=64"`
	CountryCode      string               `json:"countryCode" binding:"max=8"`
	Continent        string               `json:"continent" binding:"required,oneof=亚洲 欧洲 北美洲 大洋洲 非洲 南美洲"`
	Lat              float64              `json:"lat" binding:"gte=-90,lte=90"`
	Lng              float64              `json:"lng" binding:"gte=-180,lte=180"`
	Status           string               `json:"status" binding:"required,oneof=upcoming planning wishlist"`
	TargetDate       *string              `json:"targetDate" binding:"omitempty,len=10"`
	TargetSeason     string               `json:"targetSeason" binding:"max=64"`
	EstimatedDays    int                  `json:"estimatedDays" binding:"required,min=1,max=365"`
	EstimatedBudget  int                  `json:"estimatedBudget" binding:"min=0"`
	CoverImage       string               `json:"coverImage" binding:"max=512"`
	FallbackGradient string               `json:"fallbackGradient" binding:"max=255"`
	ArtworkTheme     string               `json:"artworkTheme" binding:"max=32"`
	Tags             []string             `json:"tags"`
	Notes            string               `json:"notes"`
	Checklist        []ChecklistItemInput `json:"checklist"`
	Itinerary        []ItineraryDayInput  `json:"itinerary"`
}

type UpdatePlanStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=upcoming planning wishlist"`
}

type AddChecklistItemRequest struct {
	Text string `json:"text" binding:"required,max=255"`
}

type UpdateChecklistItemRequest struct {
	Text *string `json:"text" binding:"omitempty,max=255"`
	Done *bool   `json:"done"`
}

type AddItineraryDayRequest struct {
	Title      string   `json:"title" binding:"required,max=128"`
	Activities []string `json:"activities"`
}

type UpdateItineraryDayRequest struct {
	Title      string   `json:"title" binding:"required,max=128"`
	Activities []string `json:"activities"`
}

type ConvertPlanRequest struct {
	StartDate   *string `json:"startDate" binding:"omitempty,len=10"`
	EndDate     *string `json:"endDate" binding:"omitempty,len=10"`
	Days        *int    `json:"days" binding:"omitempty,min=1,max=365"`
	Rating      *int    `json:"rating" binding:"omitempty,min=1,max=5"`
	Companions  *string `json:"companions" binding:"omitempty,max=64"`
	BudgetSpent *int    `json:"budgetSpent" binding:"omitempty,min=0"`
	Summary     *string `json:"summary" binding:"omitempty,max=512"`
	Journal     *string `json:"journal"`
}

type BackupPayload struct {
	Profile       *model.UserProfile   `json:"profile"`
	VisitedPlaces []model.VisitedPlace `json:"visitedPlaces"`
	TravelPlans   []model.TravelPlan   `json:"travelPlans"`
}
