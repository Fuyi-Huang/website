package service

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"website/server/internal/plan/dto"
	"website/server/internal/plan/model"
	"website/server/internal/plan/repository"
)

var (
	ErrNotFound = errors.New("record not found")
)

var allContinents = []string{"亚洲", "欧洲", "北美洲", "大洋洲", "非洲", "南美洲"}

type TravelService struct {
	db          *gorm.DB
	profileRepo *repository.ProfileRepository
	visitedRepo *repository.VisitedRepository
	planRepo    *repository.PlanRepository
}

func NewTravelService(
	db *gorm.DB,
	profileRepo *repository.ProfileRepository,
	visitedRepo *repository.VisitedRepository,
	planRepo *repository.PlanRepository,
) *TravelService {
	return &TravelService{
		db:          db,
		profileRepo: profileRepo,
		visitedRepo: visitedRepo,
		planRepo:    planRepo,
	}
}

func (s *TravelService) PingDB() error {
	if s.db == nil {
		return nil
	}
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

// ==================== Profile ====================

func (s *TravelService) GetProfile(userID uint64, defaultName string) (*model.UserProfile, error) {
	return s.profileRepo.GetOrCreate(userID, defaultName)
}

func (s *TravelService) UpdateProfile(userID uint64, defaultName string, req dto.UpdateProfileRequest) (*model.UserProfile, error) {
	profile, err := s.profileRepo.GetOrCreate(userID, defaultName)
	if err != nil {
		return nil, err
	}
	profile.Name = strings.TrimSpace(req.Name)
	profile.Tagline = strings.TrimSpace(req.Tagline)
	if req.HomeCity != nil && strings.TrimSpace(*req.HomeCity) != "" {
		profile.HomeCity = strings.TrimSpace(*req.HomeCity)
	}
	if req.HomeLat != nil {
		profile.HomeLat = *req.HomeLat
	}
	if req.HomeLng != nil {
		profile.HomeLng = *req.HomeLng
	}
	if req.AnnualGoalCities != nil {
		profile.AnnualGoalCities = *req.AnnualGoalCities
	}
	if err := s.profileRepo.Save(userID, profile); err != nil {
		return nil, err
	}
	return profile, nil
}

// ==================== Visited Places ====================

func (s *TravelService) ListVisited(userID uint64, continent, keyword string) ([]model.VisitedPlace, error) {
	places, err := s.visitedRepo.List(userID, continent, keyword)
	if err != nil {
		return nil, err
	}
	if places == nil {
		places = []model.VisitedPlace{}
	}
	return places, nil
}

func (s *TravelService) GetVisited(userID uint64, id string) (*model.VisitedPlace, error) {
	place, err := s.visitedRepo.GetByID(userID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return place, err
}

func (s *TravelService) CreateVisited(userID uint64, req dto.UpsertVisitedRequest) (*model.VisitedPlace, error) {
	endDate := normalizeEndDate(req.StartDate, req.EndDate, req.Days)
	tags := cleanStringSlice(req.Tags, []string{"旅行记录"})
	highlights := cleanStringSlice(req.Highlights, []string{fmt.Sprintf("漫步 %s 街头感受当地氛围", strings.TrimSpace(req.City))})

	summary := strings.TrimSpace(req.Summary)
	if summary == "" {
		summary = fmt.Sprintf("在 %s 度过了难忘的 %d 天旅程。", strings.TrimSpace(req.City), req.Days)
	}
	journal := strings.TrimSpace(req.Journal)
	if journal == "" {
		journal = summary
	}

	artwork := strings.TrimSpace(req.ArtworkTheme)
	if artwork == "" {
		artwork = "dali"
	}
	gradient := strings.TrimSpace(req.FallbackGradient)
	if gradient == "" {
		gradient = "linear-gradient(135deg, #2E5B75 0%, #D98A5F 100%)"
	}

	place := &model.VisitedPlace{
		ID:               newID("v"),
		UserID:           userID,
		City:             strings.TrimSpace(req.City),
		Country:          strings.TrimSpace(req.Country),
		CountryCode:      strings.TrimSpace(req.CountryCode),
		Continent:        req.Continent,
		Lat:              req.Lat,
		Lng:              req.Lng,
		StartDate:        req.StartDate,
		EndDate:          endDate,
		Days:             req.Days,
		Rating:           req.Rating,
		Companions:       defaultString(req.Companions, "自由行"),
		BudgetSpent:      req.BudgetSpent,
		CoverImage:       strings.TrimSpace(req.CoverImage),
		FallbackGradient: gradient,
		ArtworkTheme:     artwork,
		Tags:             model.StringSlice(tags),
		Summary:          summary,
		Journal:          journal,
		Highlights:       model.StringSlice(highlights),
		FavoriteFood:     trimOptionalString(req.FavoriteFood),
	}

	if err := s.visitedRepo.Create(place); err != nil {
		return nil, err
	}
	return place, nil
}

func (s *TravelService) UpdateVisited(userID uint64, id string, req dto.UpsertVisitedRequest) (*model.VisitedPlace, error) {
	place, err := s.visitedRepo.GetByID(userID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	place.City = strings.TrimSpace(req.City)
	place.Country = strings.TrimSpace(req.Country)
	place.CountryCode = strings.TrimSpace(req.CountryCode)
	place.Continent = req.Continent
	place.Lat = req.Lat
	place.Lng = req.Lng
	place.StartDate = req.StartDate
	place.EndDate = normalizeEndDate(req.StartDate, req.EndDate, req.Days)
	place.Days = req.Days
	place.Rating = req.Rating
	place.Companions = defaultString(req.Companions, "自由行")
	place.BudgetSpent = req.BudgetSpent
	place.CoverImage = strings.TrimSpace(req.CoverImage)
	if strings.TrimSpace(req.FallbackGradient) != "" {
		place.FallbackGradient = strings.TrimSpace(req.FallbackGradient)
	}
	if strings.TrimSpace(req.ArtworkTheme) != "" {
		place.ArtworkTheme = strings.TrimSpace(req.ArtworkTheme)
	}
	place.Tags = model.StringSlice(cleanStringSlice(req.Tags, []string{"旅行记录"}))
	place.Summary = strings.TrimSpace(req.Summary)
	place.Journal = strings.TrimSpace(req.Journal)
	place.Highlights = model.StringSlice(cleanStringSlice(req.Highlights, nil))
	place.FavoriteFood = trimOptionalString(req.FavoriteFood)

	if err := s.visitedRepo.Update(place); err != nil {
		return nil, err
	}
	return place, nil
}

func (s *TravelService) DeleteVisited(userID uint64, id string) error {
	affected, err := s.visitedRepo.Delete(userID, id)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ==================== Travel Plans ====================

func (s *TravelService) ListPlans(userID uint64, status string) ([]model.TravelPlan, error) {
	plans, err := s.planRepo.List(userID, status)
	if err != nil {
		return nil, err
	}
	if plans == nil {
		plans = []model.TravelPlan{}
	}
	return plans, nil
}

func (s *TravelService) GetPlan(userID uint64, id string) (*model.TravelPlan, error) {
	plan, err := s.planRepo.GetByID(userID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return plan, err
}

func (s *TravelService) CreatePlan(userID uint64, req dto.UpsertPlanRequest) (*model.TravelPlan, error) {
	planID := newID("p")

	checklist := make([]model.PlanChecklistItem, 0, len(req.Checklist))
	for i, item := range req.Checklist {
		text := strings.TrimSpace(item.Text)
		if text == "" {
			continue
		}
		checklist = append(checklist, model.PlanChecklistItem{
			ID:        newID("c"),
			PlanID:    planID,
			Text:      text,
			Done:      item.Done,
			SortOrder: i + 1,
		})
	}

	itinerary := make([]model.PlanItinerary, 0, len(req.Itinerary))
	for i, day := range req.Itinerary {
		title := strings.TrimSpace(day.Title)
		if title == "" {
			continue
		}
		acts := cleanStringSlice(day.Activities, []string{"自由探索当地街区"})
		itinerary = append(itinerary, model.PlanItinerary{
			ID:         newID("i"),
			PlanID:     planID,
			Day:        i + 1,
			Title:      title,
			Activities: model.StringSlice(acts),
		})
	}
	if len(itinerary) == 0 {
		itinerary = append(itinerary, model.PlanItinerary{
			ID:         newID("i"),
			PlanID:     planID,
			Day:        1,
			Title:      fmt.Sprintf("抵达 %s · 城市初印象", strings.TrimSpace(req.City)),
			Activities: model.StringSlice{"办理入住稍作休整", "漫步核心街区品尝地道晚餐"},
		})
	}

	artwork := strings.TrimSpace(req.ArtworkTheme)
	if artwork == "" {
		artwork = "alps"
	}
	gradient := strings.TrimSpace(req.FallbackGradient)
	if gradient == "" {
		gradient = "linear-gradient(135deg, #2C5364 0%, #4A8B7C 50%, #D7E5DE 100%)"
	}

	plan := &model.TravelPlan{
		ID:               planID,
		UserID:           userID,
		Title:            strings.TrimSpace(req.Title),
		City:             strings.TrimSpace(req.City),
		Country:          strings.TrimSpace(req.Country),
		CountryCode:      strings.TrimSpace(req.CountryCode),
		Continent:        req.Continent,
		Lat:              req.Lat,
		Lng:              req.Lng,
		Status:           req.Status,
		TargetDate:       trimOptionalString(req.TargetDate),
		TargetSeason:     defaultString(req.TargetSeason, "待定季节"),
		EstimatedDays:    req.EstimatedDays,
		EstimatedBudget:  req.EstimatedBudget,
		CoverImage:       strings.TrimSpace(req.CoverImage),
		FallbackGradient: gradient,
		ArtworkTheme:     artwork,
		Tags:             model.StringSlice(cleanStringSlice(req.Tags, []string{"心愿之旅"})),
		Notes:            strings.TrimSpace(req.Notes),
		Checklist:        checklist,
		Itinerary:        itinerary,
	}

	if err := s.planRepo.Create(plan); err != nil {
		return nil, err
	}
	return plan, nil
}

func (s *TravelService) UpdatePlan(userID uint64, id string, req dto.UpsertPlanRequest) (*model.TravelPlan, error) {
	exists, err := s.planRepo.Exists(userID, id)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	updates := map[string]any{
		"title":            strings.TrimSpace(req.Title),
		"city":             strings.TrimSpace(req.City),
		"country":          strings.TrimSpace(req.Country),
		"country_code":     strings.TrimSpace(req.CountryCode),
		"continent":        req.Continent,
		"lat":              req.Lat,
		"lng":              req.Lng,
		"status":           req.Status,
		"target_date":      trimOptionalString(req.TargetDate),
		"target_season":    defaultString(req.TargetSeason, "待定季节"),
		"estimated_days":   req.EstimatedDays,
		"estimated_budget": req.EstimatedBudget,
		"cover_image":      strings.TrimSpace(req.CoverImage),
		"tags":             model.StringSlice(cleanStringSlice(req.Tags, []string{"心愿之旅"})),
		"notes":            strings.TrimSpace(req.Notes),
	}
	if strings.TrimSpace(req.FallbackGradient) != "" {
		updates["fallback_gradient"] = strings.TrimSpace(req.FallbackGradient)
	}
	if strings.TrimSpace(req.ArtworkTheme) != "" {
		updates["artwork_theme"] = strings.TrimSpace(req.ArtworkTheme)
	}

	var checklistPtr *[]model.PlanChecklistItem
	if req.Checklist != nil {
		items := make([]model.PlanChecklistItem, 0, len(req.Checklist))
		for i, item := range req.Checklist {
			text := strings.TrimSpace(item.Text)
			if text == "" {
				continue
			}
			items = append(items, model.PlanChecklistItem{
				ID:        newID("c"),
				PlanID:    id,
				Text:      text,
				Done:      item.Done,
				SortOrder: i + 1,
			})
		}
		checklistPtr = &items
	}

	if err := s.planRepo.UpdateWithChecklist(userID, id, updates, checklistPtr); err != nil {
		return nil, err
	}
	return s.planRepo.GetByID(userID, id)
}

func (s *TravelService) UpdatePlanStatus(userID uint64, id, status string) (*model.TravelPlan, error) {
	affected, err := s.planRepo.UpdateFields(userID, id, map[string]any{"status": status})
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return s.planRepo.GetByID(userID, id)
}

func (s *TravelService) DeletePlan(userID uint64, id string) error {
	affected, err := s.planRepo.Delete(userID, id)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ==================== Checklist & Itinerary ====================

func (s *TravelService) AddChecklistItem(userID uint64, planID string, req dto.AddChecklistItemRequest) (*model.PlanChecklistItem, error) {
	exists, err := s.planRepo.Exists(userID, planID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	item := &model.PlanChecklistItem{
		ID:     newID("c"),
		PlanID: planID,
		Text:   strings.TrimSpace(req.Text),
		Done:   false,
	}
	if err := s.planRepo.AddChecklistItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *TravelService) UpdateChecklistItem(userID uint64, planID, itemID string, req dto.UpdateChecklistItemRequest) (*model.PlanChecklistItem, error) {
	exists, err := s.planRepo.Exists(userID, planID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	item, err := s.planRepo.GetChecklistItem(planID, itemID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if req.Text != nil && strings.TrimSpace(*req.Text) != "" {
		item.Text = strings.TrimSpace(*req.Text)
	}
	if req.Done != nil {
		item.Done = *req.Done
	}

	if err := s.planRepo.SaveChecklistItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *TravelService) DeleteChecklistItem(userID uint64, planID, itemID string) error {
	exists, err := s.planRepo.Exists(userID, planID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}

	affected, err := s.planRepo.DeleteChecklistItem(planID, itemID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *TravelService) AddItineraryDay(userID uint64, planID string, req dto.AddItineraryDayRequest) (*model.PlanItinerary, error) {
	exists, err := s.planRepo.Exists(userID, planID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	acts := cleanStringSlice(req.Activities, []string{"自由探索当地街区"})
	day := &model.PlanItinerary{
		ID:         newID("i"),
		PlanID:     planID,
		Title:      strings.TrimSpace(req.Title),
		Activities: model.StringSlice(acts),
	}
	if err := s.planRepo.AddItineraryDay(day); err != nil {
		return nil, err
	}
	return day, nil
}

func (s *TravelService) UpdateItineraryDay(userID uint64, planID, dayID string, req dto.UpdateItineraryDayRequest) (*model.PlanItinerary, error) {
	exists, err := s.planRepo.Exists(userID, planID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	day, err := s.planRepo.GetItineraryDay(planID, dayID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	day.Title = strings.TrimSpace(req.Title)
	day.Activities = model.StringSlice(cleanStringSlice(req.Activities, []string{"自由探索当地街区"}))
	if err := s.planRepo.SaveItineraryDay(day); err != nil {
		return nil, err
	}
	return day, nil
}

func (s *TravelService) DeleteItineraryDay(userID uint64, planID, dayID string) error {
	exists, err := s.planRepo.Exists(userID, planID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}

	affected, err := s.planRepo.DeleteItineraryDayAndReorder(planID, dayID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ==================== Convert Plan -> Visited ====================

func (s *TravelService) ConvertPlanToVisited(userID uint64, planID string, req *dto.ConvertPlanRequest) (*model.VisitedPlace, error) {
	var created *model.VisitedPlace

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var plan model.TravelPlan
		if err := tx.Preload("Itinerary", func(db *gorm.DB) *gorm.DB {
			return db.Order("day ASC")
		}).First(&plan, "id = ? AND user_id = ?", planID, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}

		today := time.Now().Format("2006-01-02")
		startDate := today
		if plan.TargetDate != nil && *plan.TargetDate != "" {
			startDate = *plan.TargetDate
		}
		if req != nil && req.StartDate != nil && *req.StartDate != "" {
			startDate = *req.StartDate
		}

		days := plan.EstimatedDays
		if days <= 0 {
			days = 1
		}
		if req != nil && req.Days != nil && *req.Days > 0 {
			days = *req.Days
		}

		endDateInput := ""
		if req != nil && req.EndDate != nil {
			endDateInput = *req.EndDate
		}
		endDate := normalizeEndDate(startDate, endDateInput, days)

		rating := 5
		if req != nil && req.Rating != nil {
			rating = *req.Rating
		}
		companions := "如愿成行"
		if req != nil && req.Companions != nil && strings.TrimSpace(*req.Companions) != "" {
			companions = strings.TrimSpace(*req.Companions)
		}

		budget := plan.EstimatedBudget
		budgetPtr := &budget
		if req != nil && req.BudgetSpent != nil {
			budgetPtr = req.BudgetSpent
		}

		summary := fmt.Sprintf("心愿达成！完成了「%s」的 %d 天旅程。", plan.Title, days)
		if req != nil && req.Summary != nil && strings.TrimSpace(*req.Summary) != "" {
			summary = strings.TrimSpace(*req.Summary)
		}

		journal := plan.Notes
		if req != nil && req.Journal != nil && strings.TrimSpace(*req.Journal) != "" {
			journal = strings.TrimSpace(*req.Journal)
		}

		highlights := make([]string, 0, len(plan.Itinerary))
		for _, d := range plan.Itinerary {
			highlights = append(highlights, fmt.Sprintf("Day %d：%s", d.Day, d.Title))
		}
		if len(highlights) == 0 {
			highlights = append(highlights, fmt.Sprintf("打卡 %s", plan.City))
		}

		primaryCity := strings.TrimSpace(strings.Split(plan.City, " / ")[0])
		if primaryCity == "" {
			primaryCity = plan.City
		}

		place := &model.VisitedPlace{
			ID:               newID("v"),
			UserID:           userID,
			City:             primaryCity,
			Country:          plan.Country,
			CountryCode:      plan.CountryCode,
			Continent:        plan.Continent,
			Lat:              plan.Lat,
			Lng:              plan.Lng,
			StartDate:        startDate,
			EndDate:          endDate,
			Days:             days,
			Rating:           rating,
			Companions:       companions,
			BudgetSpent:      budgetPtr,
			CoverImage:       plan.CoverImage,
			FallbackGradient: plan.FallbackGradient,
			ArtworkTheme:     plan.ArtworkTheme,
			Tags:             plan.Tags,
			Summary:          summary,
			Journal:          journal,
			Highlights:       model.StringSlice(highlights),
		}

		if err := tx.Create(place).Error; err != nil {
			return err
		}
		if err := tx.Delete(&model.TravelPlan{}, "id = ? AND user_id = ?", plan.ID, userID).Error; err != nil {
			return err
		}

		created = place
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// ==================== Insights ====================

func (s *TravelService) GetInsights(userID uint64, defaultName string) (*dto.InsightsResponse, error) {
	profile, err := s.profileRepo.GetOrCreate(userID, defaultName)
	if err != nil {
		return nil, err
	}
	visited, err := s.visitedRepo.List(userID, "", "")
	if err != nil {
		return nil, err
	}
	plans, err := s.planRepo.List(userID, "")
	if err != nil {
		return nil, err
	}

	countries := make(map[string]struct{})
	continents := make(map[string]struct{})
	yearMap := make(map[string]*dto.YearStat)
	tagMap := make(map[string]int)

	totalDays := 0
	totalSpent := 0

	for _, p := range visited {
		countries[p.Country] = struct{}{}
		continents[p.Continent] = struct{}{}
		totalDays += p.Days
		if p.BudgetSpent != nil {
			totalSpent += *p.BudgetSpent
		}

		if len(p.StartDate) >= 4 {
			yr := p.StartDate[:4]
			stat, ok := yearMap[yr]
			if !ok {
				stat = &dto.YearStat{Year: yr}
				yearMap[yr] = stat
			}
			stat.Trips++
			stat.Days += p.Days
		}

		for _, t := range p.Tags {
			tagMap[t]++
		}
	}

	byYear := make([]dto.YearStat, 0, len(yearMap))
	for _, st := range yearMap {
		byYear = append(byYear, *st)
	}
	sort.Slice(byYear, func(i, j int) bool {
		return byYear[i].Year < byYear[j].Year
	})

	topTags := make([]dto.TagStat, 0, len(tagMap))
	for tag, count := range tagMap {
		topTags = append(topTags, dto.TagStat{Tag: tag, Count: count})
	}
	sort.Slice(topTags, func(i, j int) bool {
		if topTags[i].Count == topTags[j].Count {
			return topTags[i].Tag < topTags[j].Tag
		}
		return topTags[i].Count > topTags[j].Count
	})
	if len(topTags) > 8 {
		topTags = topTags[:8]
	}

	continentStats := make([]dto.ContinentStat, 0, len(allContinents))
	for _, c := range allContinents {
		vCount, pCount := 0, 0
		for _, v := range visited {
			if v.Continent == c {
				vCount++
			}
		}
		for _, p := range plans {
			if p.Continent == c {
				pCount++
			}
		}
		continentStats = append(continentStats, dto.ContinentStat{
			Name:    c,
			Visited: vCount,
			Planned: pCount,
		})
	}

	badges := []dto.BadgeStatus{
		{Title: "世界初探者", Desc: "累计打卡 5 座及以上城市", Unlocked: len(visited) >= 5},
		{Title: "跨洲旅人", Desc: "足迹跨越 2 个及以上大洲", Unlocked: len(continents) >= 2},
		{Title: "慢游收藏家", Desc: "累计在路上的天数超过 30 天", Unlocked: totalDays >= 30},
		{Title: "行动派规划师", Desc: "维护 3 个及以上未来旅行计划", Unlocked: len(plans) >= 3},
	}

	return &dto.InsightsResponse{
		CityCount:        len(visited),
		CountryCount:     len(countries),
		ContinentCount:   len(continents),
		TotalDays:        totalDays,
		TotalSpent:       totalSpent,
		PlanCount:        len(plans),
		AnnualGoalCities: profile.AnnualGoalCities,
		ByYear:           byYear,
		TopTags:          topTags,
		ContinentCounts:  continentStats,
		Badges:           badges,
	}, nil
}

// ==================== Backup Export / Import / Reset ====================

func (s *TravelService) ExportBackup(userID uint64, defaultName string) (*dto.BackupPayload, error) {
	profile, err := s.profileRepo.GetOrCreate(userID, defaultName)
	if err != nil {
		return nil, err
	}
	visited, err := s.ListVisited(userID, "", "")
	if err != nil {
		return nil, err
	}
	plans, err := s.ListPlans(userID, "")
	if err != nil {
		return nil, err
	}
	return &dto.BackupPayload{
		Profile:       profile,
		VisitedPlaces: visited,
		TravelPlans:   plans,
	}, nil
}

func (s *TravelService) ImportBackup(userID uint64, payload dto.BackupPayload) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Scope deletion strictly to the authenticated user's records.
		var existingPlanIDs []string
		if err := tx.Model(&model.TravelPlan{}).Where("user_id = ?", userID).Pluck("id", &existingPlanIDs).Error; err != nil {
			return err
		}
		if len(existingPlanIDs) > 0 {
			if err := tx.Where("plan_id IN ?", existingPlanIDs).Delete(&model.PlanChecklistItem{}).Error; err != nil {
				return err
			}
			if err := tx.Where("plan_id IN ?", existingPlanIDs).Delete(&model.PlanItinerary{}).Error; err != nil {
				return err
			}
			if err := tx.Where("user_id = ?", userID).Delete(&model.TravelPlan{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("user_id = ?", userID).Delete(&model.VisitedPlace{}).Error; err != nil {
			return err
		}

		if payload.Profile != nil {
			p := *payload.Profile
			p.UserID = userID
			if err := tx.Save(&p).Error; err != nil {
				return err
			}
		}

		for _, place := range payload.VisitedPlaces {
			p := place
			p.UserID = userID
			p.ID = newID("v")
			if p.Tags == nil {
				p.Tags = model.StringSlice{}
			}
			if p.Highlights == nil {
				p.Highlights = model.StringSlice{}
			}
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		}

		for _, plan := range payload.TravelPlans {
			p := plan
			p.UserID = userID
			p.ID = newID("p")
			if p.Tags == nil {
				p.Tags = model.StringSlice{}
			}
			for i := range p.Checklist {
				p.Checklist[i].ID = newID("c")
				p.Checklist[i].PlanID = p.ID
				p.Checklist[i].SortOrder = i + 1
			}
			for i := range p.Itinerary {
				p.Itinerary[i].ID = newID("i")
				p.Itinerary[i].PlanID = p.ID
				if p.Itinerary[i].Day <= 0 {
					p.Itinerary[i].Day = i + 1
				}
				if p.Itinerary[i].Activities == nil {
					p.Itinerary[i].Activities = model.StringSlice{}
				}
			}
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *TravelService) ResetDemoData(userID uint64, defaultName string) (*dto.BackupPayload, error) {
	defProfile := repository.DefaultProfile(userID, defaultName)
	err := s.ImportBackup(userID, dto.BackupPayload{
		Profile:       &defProfile,
		VisitedPlaces: repository.DefaultVisitedPlacesForUser(userID),
		TravelPlans:   repository.DefaultTravelPlansForUser(userID),
	})
	if err != nil {
		return nil, err
	}
	return s.ExportBackup(userID, defaultName)
}

// ==================== Helpers ====================

func newID(prefix string) string {
	return prefix + "-" + strings.ReplaceAll(uuid.NewString(), "-", "")
}

func normalizeEndDate(startDate, endDate string, days int) string {
	if len(endDate) == 10 {
		return endDate
	}
	t, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return startDate
	}
	if days < 1 {
		days = 1
	}
	return t.AddDate(0, 0, days-1).Format("2006-01-02")
}

func cleanStringSlice(in []string, fallback []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 && len(fallback) > 0 {
		return fallback
	}
	return out
}

func defaultString(val, fallback string) string {
	if trimmed := strings.TrimSpace(val); trimmed != "" {
		return trimmed
	}
	return fallback
}

func trimOptionalString(val *string) *string {
	if val == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*val)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
