package repository

import (
	"strings"

	"gorm.io/gorm"

	"website/server/internal/plan/model"
)

type PlanRepository struct {
	db *gorm.DB
}

func NewPlanRepository(db *gorm.DB) *PlanRepository {
	return &PlanRepository{db: db}
}

func (r *PlanRepository) preloadRelations(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Checklist", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("sort_order ASC, id ASC")
		}).
		Preload("Itinerary", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("day ASC")
		})
}

func (r *PlanRepository) List(userID uint64, status string) ([]model.TravelPlan, error) {
	query := r.preloadRelations(r.db.Model(&model.TravelPlan{}).Where("user_id = ?", userID))
	if s := strings.TrimSpace(status); s != "" && s != "all" {
		query = query.Where("status = ?", s)
	}

	var plans []model.TravelPlan
	if err := query.Order("FIELD(status, 'upcoming', 'planning', 'wishlist') ASC, CASE WHEN target_date IS NULL OR target_date = '' THEN 1 ELSE 0 END ASC, target_date ASC, created_at DESC").Find(&plans).Error; err != nil {
		return nil, err
	}
	for i := range plans {
		if plans[i].Checklist == nil {
			plans[i].Checklist = []model.PlanChecklistItem{}
		}
		if plans[i].Itinerary == nil {
			plans[i].Itinerary = []model.PlanItinerary{}
		}
	}
	return plans, nil
}

func (r *PlanRepository) GetByID(userID uint64, id string) (*model.TravelPlan, error) {
	var plan model.TravelPlan
	if err := r.preloadRelations(r.db).First(&plan, "id = ? AND user_id = ?", id, userID).Error; err != nil {
		return nil, err
	}
	if plan.Checklist == nil {
		plan.Checklist = []model.PlanChecklistItem{}
	}
	if plan.Itinerary == nil {
		plan.Itinerary = []model.PlanItinerary{}
	}
	return &plan, nil
}

func (r *PlanRepository) Create(plan *model.TravelPlan) error {
	return r.db.Create(plan).Error
}

func (r *PlanRepository) UpdateFields(userID uint64, id string, updates map[string]any) (int64, error) {
	res := r.db.Model(&model.TravelPlan{}).Where("id = ? AND user_id = ?", id, userID).Updates(updates)
	return res.RowsAffected, res.Error
}

func (r *PlanRepository) UpdateWithChecklist(
	userID uint64,
	id string,
	updates map[string]any,
	checklist *[]model.PlanChecklistItem,
) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.TravelPlan{}).
			Where("id = ? AND user_id = ?", id, userID).
			Updates(updates).Error; err != nil {
			return err
		}
		if checklist != nil {
			if err := tx.Delete(&model.PlanChecklistItem{}, "plan_id = ?", id).Error; err != nil {
				return err
			}
			if len(*checklist) > 0 {
				if err := tx.Create(checklist).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *PlanRepository) Delete(userID uint64, id string) (int64, error) {
	res := r.db.Delete(&model.TravelPlan{}, "id = ? AND user_id = ?", id, userID)
	return res.RowsAffected, res.Error
}

func (r *PlanRepository) Exists(userID uint64, id string) (bool, error) {
	var count int64
	if err := r.db.Model(&model.TravelPlan{}).Where("id = ? AND user_id = ?", id, userID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *PlanRepository) AddChecklistItem(item *model.PlanChecklistItem) error {
	var maxOrder int
	r.db.Model(&model.PlanChecklistItem{}).
		Where("plan_id = ?", item.PlanID).
		Select("COALESCE(MAX(sort_order), 0)").
		Scan(&maxOrder)
	item.SortOrder = maxOrder + 1
	return r.db.Create(item).Error
}

func (r *PlanRepository) GetChecklistItem(planID, itemID string) (*model.PlanChecklistItem, error) {
	var item model.PlanChecklistItem
	if err := r.db.First(&item, "id = ? AND plan_id = ?", itemID, planID).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PlanRepository) SaveChecklistItem(item *model.PlanChecklistItem) error {
	return r.db.Save(item).Error
}

func (r *PlanRepository) DeleteChecklistItem(planID, itemID string) (int64, error) {
	res := r.db.Delete(&model.PlanChecklistItem{}, "id = ? AND plan_id = ?", itemID, planID)
	return res.RowsAffected, res.Error
}

func (r *PlanRepository) AddItineraryDay(day *model.PlanItinerary) error {
	var maxDay int
	r.db.Model(&model.PlanItinerary{}).
		Where("plan_id = ?", day.PlanID).
		Select("COALESCE(MAX(day), 0)").
		Scan(&maxDay)
	day.Day = maxDay + 1
	return r.db.Create(day).Error
}

func (r *PlanRepository) GetItineraryDay(planID, dayID string) (*model.PlanItinerary, error) {
	var item model.PlanItinerary
	if err := r.db.First(&item, "id = ? AND plan_id = ?", dayID, planID).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PlanRepository) SaveItineraryDay(day *model.PlanItinerary) error {
	return r.db.Save(day).Error
}

func (r *PlanRepository) DeleteItineraryDayAndReorder(planID, dayID string) (int64, error) {
	var deleted int64
	err := r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&model.PlanItinerary{}, "id = ? AND plan_id = ?", dayID, planID)
		if res.Error != nil {
			return res.Error
		}
		deleted = res.RowsAffected
		if deleted == 0 {
			return nil
		}

		var remaining []model.PlanItinerary
		if err := tx.Where("plan_id = ?", planID).Order("day ASC").Find(&remaining).Error; err != nil {
			return err
		}
		for i := range remaining {
			newDay := i + 1
			if remaining[i].Day != newDay {
				if err := tx.Model(&model.PlanItinerary{}).
					Where("id = ?", remaining[i].ID).
					Update("day", newDay).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	return deleted, err
}
