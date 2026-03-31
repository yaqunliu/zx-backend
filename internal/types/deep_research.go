package types

import (
	"time"
	"zx-backend/internal/model"
)

// CreateDeepResearchReportRequest 创建深度研究报告请求
type CreateDeepResearchReportRequest struct {
	StockCode string `json:"stock_code" binding:"required"`
}

// CreateDeepResearchReportResponse 创建深度研究报告响应
type CreateDeepResearchReportResponse struct {
	ReportID string `json:"report_id"`
	Status   string `json:"status"`
	Message  string `json:"message"`
}

// GetDeepResearchReportResponse 获取深度研究报告响应
type GetDeepResearchReportResponse struct {
	ReportID     string            `json:"report_id"`               // 报告UUID
	StockCode    string            `json:"stock_code"`              // 股票代码
	StockName    string            `json:"stock_name"`              // 股票名称
	CompanyName  string            `json:"company_name"`            // 公司名称
	Title        string            `json:"title"`                   // 报告标题
	Status       string            `json:"status"`                  // 状态：pending/processing/completed/failed
	CurrentStage int               `json:"current_stage,omitempty"` // 当前阶段（生成中时返回）
	TotalStages  int               `json:"total_stages,omitempty"`  // 总阶段数（生成中时返回）
	Data         *DeepResearchData `json:"data,omitempty"`          // 报告数据（已完成时返回）
	Stages       []ReportStageInfo `json:"stages,omitempty"`        // 阶段详情（失败时返回）
	CreatedAt    time.Time         `json:"created_at"`              // 创建时间
	CompletedAt  *time.Time        `json:"completed_at,omitempty"`  // 完成时间
}

// DeepResearchData 深度研究报告数据
type DeepResearchData struct {
	IndustryAnalysis *model.DeepIndustryAnalysis `json:"industry_analysis,omitempty"` // 行业分析
	CompanyAnalysis  *model.DeepCompanyAnalysis  `json:"company_analysis,omitempty"`  // 公司分析
	InvestmentAdvice *model.DeepInvestmentAdvice `json:"investment_advice,omitempty"` // 投资建议
	Summary          *model.DeepSummary          `json:"summary,omitempty"`           // 摘要
	OtherData        *model.OtherData            `json:"other_data,omitempty"`        // 其他数据
	References       []References                `json:"references,omitempty"`        // 参考资料
}

type References struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
