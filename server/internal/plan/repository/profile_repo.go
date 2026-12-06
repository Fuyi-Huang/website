package repository

import (
	"errors"

	"gorm.io/gorm"

	"website/server/internal/plan/model"
)

type ProfileRepository struct {
	db       *gorm.DB
	seedDemo bool
}

func NewProfileRepository(db *gorm.DB, seedDemo bool) *ProfileRepository {
	return &ProfileRepository{db: db, seedDemo: seedDemo}
}

// GetOrCreate fetches the user's travel profile; on first visit it initializes a default profile
// (and optional demo records isolated to this userID).
func (r *ProfileRepository) GetOrCreate(userID uint64, defaultName string) (*model.UserProfile, error) {
	var profile model.UserProfile
	err := r.db.First(&profile, "user_id = ?", userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		def := DefaultProfile(userID, defaultName)
		if createErr := r.db.Create(&def).Error; createErr != nil {
			return nil, createErr
		}
		if r.seedDemo {
			var visitedCount, planCount int64
			_ = r.db.Model(&model.VisitedPlace{}).Where("user_id = ?", userID).Count(&visitedCount).Error
			_ = r.db.Model(&model.TravelPlan{}).Where("user_id = ?", userID).Count(&planCount).Error
			if visitedCount == 0 && planCount == 0 {
				_ = SeedDemoRecordsForUser(r.db, userID)
			}
		}
		return &def, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *ProfileRepository) Save(userID uint64, profile *model.UserProfile) error {
	profile.UserID = userID
	return r.db.Save(profile).Error
}
