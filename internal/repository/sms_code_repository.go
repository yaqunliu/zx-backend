package repository

import (
	"time"
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type SMSCodeRepository interface {
	Create(code *model.SMSLoginCode) error
	FindLatestValidCode(phone string) (*model.SMSLoginCode, error)
	MarkAsUsed(id uint, verifyIP string) error
}

type smsCodeRepository struct {
	db *gorm.DB
}

func NewSMSCodeRepository(db *gorm.DB) SMSCodeRepository {
	return &smsCodeRepository{db: db}
}

func (r *smsCodeRepository) Create(code *model.SMSLoginCode) error {
	code.CreatedAt = time.Now()
	return r.db.Create(code).Error
}

func (r *smsCodeRepository) FindLatestValidCode(phone string) (*model.SMSLoginCode, error) {
	var code model.SMSLoginCode
	err := r.db.Where("phone = ? AND used_at IS NULL AND expired_at > ?", phone, time.Now()).
		Order("created_at DESC").
		First(&code).Error
	if err != nil {
		return nil, err
	}
	return &code, nil
}

func (r *smsCodeRepository) MarkAsUsed(id uint, verifyIP string) error {
	now := time.Now()
	return r.db.Model(&model.SMSLoginCode{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"used_at":   now,
			"verify_ip": verifyIP,
		}).Error
}
