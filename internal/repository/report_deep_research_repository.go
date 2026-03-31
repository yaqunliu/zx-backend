package repository

import (
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type ReportDeepResearchRepository interface {
	Create(report *model.ReportDeepResearch) error
	FindByReportID(reportID string) (*model.ReportDeepResearch, error)
	UpdateBasicInfo(reportID string, data string) error
	UpdateIndustryAnalysis(reportID string, data string) error
	UpdateCompanyAnalysis(reportID string, data string) error
	UpdateInvestmentAdvice(reportID string, data string) error
	UpdateSummary(reportID string, data string) error
}

type reportDeepResearchRepository struct {
	db *gorm.DB
}

func NewReportDeepResearchRepository(db *gorm.DB) ReportDeepResearchRepository {
	return &reportDeepResearchRepository{db: db}
}

func (r *reportDeepResearchRepository) Create(report *model.ReportDeepResearch) error {
	return r.db.Create(report).Error
}

func (r *reportDeepResearchRepository) FindByReportID(reportID string) (*model.ReportDeepResearch, error) {
	var report model.ReportDeepResearch
	err := r.db.Where("report_id = ?", reportID).First(&report).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *reportDeepResearchRepository) UpdateBasicInfo(reportID string, data string) error {
	return r.db.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", reportID).
		Update("basic_info", data).Error
}

func (r *reportDeepResearchRepository) UpdateIndustryAnalysis(reportID string, data string) error {
	return r.db.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", reportID).
		Update("industry_analysis", data).Error
}

func (r *reportDeepResearchRepository) UpdateCompanyAnalysis(reportID string, data string) error {
	return r.db.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", reportID).
		Update("company_analysis", data).Error
}

func (r *reportDeepResearchRepository) UpdateInvestmentAdvice(reportID string, data string) error {
	return r.db.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", reportID).
		Update("investment_advice", data).Error
}

func (r *reportDeepResearchRepository) UpdateSummary(reportID string, data string) error {
	return r.db.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", reportID).
		Update("summary", data).Error
}
