package repository

import (
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type MarketingOpportunityRepository interface {
	Create(analysis *model.MarketingOpportunityAnalysis) error
	FindByAnalysisID(analysisID string) (*model.MarketingOpportunityAnalysis, error)
	FindByUserUUID(userUUID string, limit, offset int) ([]model.MarketingOpportunityAnalysis, error)
	UpdateByAnalysisID(analysisID string, analysis *model.MarketingOpportunityAnalysis) error
}

type marketingOpportunityRepository struct {
	db *gorm.DB
}

func NewMarketingOpportunityRepository(db *gorm.DB) MarketingOpportunityRepository {
	return &marketingOpportunityRepository{db: db}
}

func (r *marketingOpportunityRepository) Create(analysis *model.MarketingOpportunityAnalysis) error {
	return r.db.Create(analysis).Error
}

func (r *marketingOpportunityRepository) FindByAnalysisID(analysisID string) (*model.MarketingOpportunityAnalysis, error) {
	var analysis model.MarketingOpportunityAnalysis
	if err := r.db.Where("analysis_id = ?", analysisID).First(&analysis).Error; err != nil {
		return nil, err
	}
	return &analysis, nil
}

func (r *marketingOpportunityRepository) FindByUserUUID(userUUID string, limit, offset int) ([]model.MarketingOpportunityAnalysis, error) {
	var analyses []model.MarketingOpportunityAnalysis
	if err := r.db.Where("user_uuid = ?", userUUID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&analyses).Error; err != nil {
		return nil, err
	}
	return analyses, nil
}

func (r *marketingOpportunityRepository) UpdateByAnalysisID(analysisID string, analysis *model.MarketingOpportunityAnalysis) error {
	return r.db.Model(&model.MarketingOpportunityAnalysis{}).
		Where("analysis_id = ?", analysisID).
		Updates(analysis).Error
}
