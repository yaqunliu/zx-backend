package repository

import (
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type HistoryRecordRepository interface {
	Create(record *model.HistoryRecord) error
	FindByRelationID(relationID string, userUUID string) (*model.HistoryRecord, error)
	FindByUserUUID(userUUID string, recordType model.HistoryRecordType, title string, page, pageSize int) ([]model.HistoryRecord, int64, error)
	UpdateStatus(relationID string, status model.HistoryRecordState) error
	UpdateStageProgress(relationID string, currentStage, totalStages int) error
	MarkCompleted(relationID string) error
	MarkFailed(relationID string) error
}

type historyRecordRepository struct {
	db *gorm.DB
}

func NewHistoryRecordRepository(db *gorm.DB) HistoryRecordRepository {
	return &historyRecordRepository{db: db}
}

func (r *historyRecordRepository) Create(record *model.HistoryRecord) error {
	return r.db.Create(record).Error
}

func (r *historyRecordRepository) FindByRelationID(relationID string, userUUID string) (*model.HistoryRecord, error) {
	var record model.HistoryRecord
	err := r.db.Where("relation_id = ? AND user_uuid = ?", relationID, userUUID).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *historyRecordRepository) FindByUserUUID(userUUID string, recordType model.HistoryRecordType, title string, page, pageSize int) ([]model.HistoryRecord, int64, error) {
	query := r.db.Model(&model.HistoryRecord{}).Where("user_uuid = ?", userUUID)

	if recordType != "" {
		query = query.Where("type = ?", recordType)
	}

	if title != "" {
		query = query.Where("title LIKE ?", "%"+title+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []model.HistoryRecord
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

func (r *historyRecordRepository) UpdateStatus(relationID string, status model.HistoryRecordState) error {
	return r.db.Model(&model.HistoryRecord{}).
		Where("relation_id = ?", relationID).
		Update("status", status).Error
}

func (r *historyRecordRepository) UpdateStageProgress(relationID string, currentStage, totalStages int) error {
	return r.db.Model(&model.HistoryRecord{}).
		Where("relation_id = ?", relationID).
		Updates(map[string]interface{}{
			"current_stage": currentStage,
			"total_stages":  totalStages,
		}).Error
}

func (r *historyRecordRepository) MarkCompleted(relationID string) error {
	return r.db.Model(&model.HistoryRecord{}).
		Where("relation_id = ?", relationID).
		Updates(map[string]interface{}{
			"status":       model.ReportStatusCompleted,
			"completed_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *historyRecordRepository) MarkFailed(relationID string) error {
	return r.db.Model(&model.HistoryRecord{}).
		Where("relation_id = ?", relationID).
		Update("status", model.ReportStatusFailed).Error
}
