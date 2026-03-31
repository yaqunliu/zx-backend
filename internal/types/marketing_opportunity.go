package types

import (
	"time"
	"zx-backend/internal/model"
)

// CreateMarketingOpportunityRequest 创建营销机会分析请求
type CreateMarketingOpportunityRequest struct {
	StockCode string `json:"stock_code" binding:"required"`
}

// CreateMarketingOpportunityResponse 创建营销机会分析响应
type CreateMarketingOpportunityResponse struct {
	AnalysisID string `json:"analysis_id"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

// GetMarketingOpportunityResponse 获取营销机会分析响应
type GetMarketingOpportunityResponse struct {
	AnalysisID   string                    `json:"analysis_id"`
	StockCode    string                    `json:"stock_code"`
	StockName    string                    `json:"stock_name"`
	CompanyName  string                    `json:"company_name"` // 公司名称
	Title        string                    `json:"title"`
	Status       string                    `json:"status"`
	CurrentStage int                       `json:"current_stage,omitempty"`
	TotalStages  int                       `json:"total_stages,omitempty"`
	CreatedAt    time.Time                 `json:"created_at"`
	CompletedAt  *time.Time                `json:"completed_at,omitempty"`
	Data         *MarketingOpportunityData `json:"data,omitempty"`
	ErrorMessage string                    `json:"error_message,omitempty"`
	LastError    string                    `json:"last_error,omitempty"`
}

// MarketingOpportunityData 营销机会分析数据
type MarketingOpportunityData struct {
	CompanyProfile              *model.CompanyProfile             `json:"company_profile"`
	CompanyLevelOpportunities   []model.MarketingOpportunity      `json:"company_level_opportunities"`
	ExecutiveLevelOpportunities []model.ExecutiveLevelOpportunity `json:"executive_level_opportunities"`
	Summary                     *model.MarketingSummary           `json:"summary"` // 综合营销切入建议
}
