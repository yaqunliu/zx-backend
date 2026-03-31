package repository

import (
	"zx-backend/internal/model"

	"gorm.io/gorm"
)

type ReportCoreSummaryRepository interface {
	Create(report *model.ReportCoreSummary) error
	FindByReportID(reportID string) (*model.ReportCoreSummary, error)
	UpdateIndustryData(reportID string, data string) error
	UpdateCompanyData(reportID string, data string) error
	UpdateInvestmentLogic(reportID string, data string) error
	UpdateOtherData(reportID string, data string) error
}

type reportCoreSummaryRepository struct {
	db *gorm.DB
}

func NewReportCoreSummaryRepository(db *gorm.DB) ReportCoreSummaryRepository {
	return &reportCoreSummaryRepository{db: db}
}

func (r *reportCoreSummaryRepository) Create(report *model.ReportCoreSummary) error {
	return r.db.Create(report).Error
}

func (r *reportCoreSummaryRepository) FindByReportID(reportID string) (*model.ReportCoreSummary, error) {
	var report model.ReportCoreSummary
	err := r.db.Where("report_id = ?", reportID).First(&report).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *reportCoreSummaryRepository) UpdateIndustryData(reportID string, data string) error {
	return r.db.Model(&model.ReportCoreSummary{}).
		Where("report_id = ?", reportID).
		Update("industry_data", data).Error
}

func (r *reportCoreSummaryRepository) UpdateCompanyData(reportID string, data string) error {
	return r.db.Model(&model.ReportCoreSummary{}).
		Where("report_id = ?", reportID).
		Update("company_data", data).Error
}

func (r *reportCoreSummaryRepository) UpdateInvestmentLogic(reportID string, data string) error {
	return r.db.Model(&model.ReportCoreSummary{}).
		Where("report_id = ?", reportID).
		Update("investment_logic", data).Error
}

func (r *reportCoreSummaryRepository) UpdateOtherData(reportID string, data string) error {
	return r.db.Model(&model.ReportCoreSummary{}).
		Where("report_id = ?", reportID).
		Update("other_data", data).Error
}
