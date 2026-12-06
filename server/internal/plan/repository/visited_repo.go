package repository

import (
	"strings"

	"gorm.io/gorm"

	"website/server/internal/plan/model"
)

type VisitedRepository struct {
	db *gorm.DB
}

func NewVisitedRepository(db *gorm.DB) *VisitedRepository {
	return &VisitedRepository{db: db}
}

func (r *VisitedRepository) List(userID uint64, continent, keyword string) ([]model.VisitedPlace, error) {
	query := r.db.Model(&model.VisitedPlace{}).Where("user_id = ?", userID)

	if c := strings.TrimSpace(continent); c != "" && c != "全部" {
		query = query.Where("continent = ?", c)
	}

	if q := strings.TrimSpace(keyword); q != "" {
		like := "%" + q + "%"
		query = query.Where(
			"(city LIKE ? OR country LIKE ? OR summary LIKE ? OR journal LIKE ? OR CAST(tags AS CHAR) LIKE ?)",
			like, like, like, like, like,
		)
	}

	var places []model.VisitedPlace
	if err := query.Order("start_date DESC, created_at DESC").Find(&places).Error; err != nil {
		return nil, err
	}
	return places, nil
}

func (r *VisitedRepository) GetByID(userID uint64, id string) (*model.VisitedPlace, error) {
	var place model.VisitedPlace
	if err := r.db.First(&place, "id = ? AND user_id = ?", id, userID).Error; err != nil {
		return nil, err
	}
	return &place, nil
}

func (r *VisitedRepository) Create(place *model.VisitedPlace) error {
	return r.db.Create(place).Error
}

func (r *VisitedRepository) Update(place *model.VisitedPlace) error {
	return r.db.Save(place).Error
}

func (r *VisitedRepository) Delete(userID uint64, id string) (int64, error) {
	res := r.db.Delete(&model.VisitedPlace{}, "id = ? AND user_id = ?", id, userID)
	return res.RowsAffected, res.Error
}
