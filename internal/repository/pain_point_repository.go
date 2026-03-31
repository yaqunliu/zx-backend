package repository

import (
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type PainPointRepository struct {
	db *gorm.DB
}

func NewPainPointRepository(db *gorm.DB) *PainPointRepository {
	return &PainPointRepository{db: db}
}

func (r *PainPointRepository) GetAll() ([]model.PainPoint, error) {
	var painPoints []model.PainPoint
	if err := r.db.Find(&painPoints).Error; err != nil {
		return nil, err
	}
	return painPoints, nil
}
