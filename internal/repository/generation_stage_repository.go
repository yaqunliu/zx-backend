package repository

import (
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type GenerationStageRepository interface {
	Create(stage *model.GenerationStage) error
	CreateBatch(stages []model.GenerationStage) error
	FindByRecordID(recordID string) ([]model.GenerationStage, error)
	FindByRecordIDAndStageOrder(recordID string, stageOrder int) (*model.GenerationStage, error)
	UpdateStatus(id uint, status model.StageStatus) error
	UpdateStageData(id uint, updates map[string]interface{}) error
	MarkStarted(id uint) error
	MarkCompleted(id uint) error
	MarkFailed(id uint, errorMessage, lastError string) error
}

type generationStageRepository struct {
	db *gorm.DB
}

func NewGenerationStageRepository(db *gorm.DB) GenerationStageRepository {
	return &generationStageRepository{db: db}
}

func (r *generationStageRepository) Create(stage *model.GenerationStage) error {
	return r.db.Create(stage).Error
}

func (r *generationStageRepository) CreateBatch(stages []model.GenerationStage) error {
	return r.db.Create(&stages).Error
}

func (r *generationStageRepository) FindByRecordID(recordID string) ([]model.GenerationStage, error) {
	var stages []model.GenerationStage
	err := r.db.Where("record_id = ?", recordID).
		Order("stage_order").
		Find(&stages).Error
	if err != nil {
		return nil, err
	}
	return stages, nil
}

func (r *generationStageRepository) FindByRecordIDAndStageOrder(recordID string, stageOrder int) (*model.GenerationStage, error) {
	var stage model.GenerationStage
	err := r.db.Where("record_id = ? AND stage_order = ?", recordID, stageOrder).First(&stage).Error
	if err != nil {
		return nil, err
	}
	return &stage, nil
}

func (r *generationStageRepository) UpdateStatus(id uint, status model.StageStatus) error {
	return r.db.Model(&model.GenerationStage{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *generationStageRepository) UpdateStageData(id uint, updates map[string]interface{}) error {
	return r.db.Model(&model.GenerationStage{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (r *generationStageRepository) MarkStarted(id uint) error {
	return r.db.Model(&model.GenerationStage{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     model.StageStatusProcessing,
			"started_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *generationStageRepository) MarkCompleted(id uint) error {
	return r.db.Model(&model.GenerationStage{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       model.StageStatusCompleted,
			"completed_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *generationStageRepository) MarkFailed(id uint, errorMessage, lastError string) error {
	return r.db.Model(&model.GenerationStage{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        model.StageStatusFailed,
			"error_message": errorMessage,
			"last_error":    lastError,
			"completed_at":  gorm.Expr("NOW()"),
		}).Error
}
