package repository

import (
	"time"
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type LoginLogRepository interface {
	Create(log *model.LoginLog) error
}

type loginLogRepository struct {
	db *gorm.DB
}

func NewLoginLogRepository(db *gorm.DB) LoginLogRepository {
	return &loginLogRepository{db: db}
}

func (r *loginLogRepository) Create(log *model.LoginLog) error {
	log.CreatedAt = time.Now()
	return r.db.Create(log).Error
}
