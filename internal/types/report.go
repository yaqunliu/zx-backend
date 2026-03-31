package types

import (
	"time"
	"zx-backend/internal/model"
)

// ========== 创建核心摘要报告相关 ==========

// CreateCoreSummaryReportRequest 创建核心摘要报告请求
type CreateCoreSummaryReportRequest struct {
	StockCode string `json:"stock_code" binding:"required"` // 股票代码
}

// CreateCoreSummaryReportResponse 创建核心摘要报告响应
type CreateCoreSummaryReportResponse struct {
	ReportID string `json:"report_id"` // 报告UUID
	Status   string `json:"status"`    // 状态
	Message  string `json:"message"`   // 提示信息
}

// ========== 获取核心摘要报告信息相关 ==========

// GetCoreSummaryReportResponse 获取核心摘要报告响应
type GetCoreSummaryReportResponse struct {
	ReportID     string            `json:"report_id"`               // 报告UUID
	StockCode    string            `json:"stock_code"`              // 股票代码
	StockName    string            `json:"stock_name"`              // 股票名称
	CompanyName  string            `json:"company_name"`            // 公司名称
	Title        string            `json:"title"`                   // 报告标题
	Status       string            `json:"status"`                  // 状态：pending/processing/completed/failed
	CurrentStage int               `json:"current_stage,omitempty"` // 当前阶段（生成中时返回）
	TotalStages  int               `json:"total_stages,omitempty"`  // 总阶段数（生成中时返回）
	Stages       []ReportStageInfo `json:"stages,omitempty"`        // 阶段详情（失败时返回）
	Data         *CoreSummaryData  `json:"data,omitempty"`          // 报告数据（已完成时返回）
	CreatedAt    time.Time         `json:"created_at"`              // 创建时间
	CompletedAt  *time.Time        `json:"completed_at,omitempty"`  // 完成时间
}

// ReportStageInfo 报告阶段信息
type ReportStageInfo struct {
	StageName    string     `json:"stage_name"`              // 阶段名称
	StageOrder   int        `json:"stage_order"`             // 阶段顺序
	Status       string     `json:"status"`                  // 状态：pending/processing/completed/failed
	RetryCount   int        `json:"retry_count"`             // 重试次数
	ErrorMessage string     `json:"error_message,omitempty"` // 历史错误信息
	LastError    string     `json:"last_error,omitempty"`    // 最后一次错误
	StartedAt    *time.Time `json:"started_at,omitempty"`    // 开始时间
	CompletedAt  *time.Time `json:"completed_at,omitempty"`  // 完成时间
}

// CoreSummaryData 核心摘要数据
type CoreSummaryData struct {
	IndustryData    *model.IndustryData    `json:"industry_data,omitempty"`    // 行业基本面
	CompanyData     *model.CompanyData     `json:"company_data,omitempty"`     // 公司基本面
	InvestmentLogic *model.InvestmentLogic `json:"investment_logic,omitempty"` // 投资逻辑
	OtherData       *model.OtherData       `json:"other_data,omitempty"`       // 其他数据
}

// ========== 获取历史记录相关 ==========

// GetHistoryRecordsRequest 获取历史记录请求
type GetHistoryRecordsRequest struct {
	Page     int    `form:"page" binding:"omitempty,min=1"`      // 页码，默认1
	PageSize int    `form:"page_size" binding:"omitempty,min=1"` // 每页数量，默认20
	Type     string `form:"type"`                                // 记录类型，可选（如：core_summary）
	Title    string `form:"title"`                               // 标题模糊搜索，可选
}

// GetHistoryRecordsResponse 获取历史记录响应
type GetHistoryRecordsResponse struct {
	Total int                 `json:"total"` // 总数
	List  []HistoryRecordItem `json:"list"`  // 历史记录列表
}

// HistoryRecordItem 历史记录条目
type HistoryRecordItem struct {
	RecordID    string     `json:"record_id"`              // 报告UUID
	Type        string     `json:"type"`                   // 记录类型
	Title       string     `json:"title"`                  // 标题
	Status      string     `json:"status"`                 // 状态
	CreatedAt   time.Time  `json:"created_at"`             // 创建时间
	CompletedAt *time.Time `json:"completed_at,omitempty"` // 完成时间
}
