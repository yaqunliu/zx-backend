package model

import (
	"fmt"
	"time"
)

// StageStatus 阶段状态
type StageStatus string

const (
	StageStatusPending    StageStatus = "pending"    // 待处理
	StageStatusProcessing StageStatus = "processing" // 处理中
	StageStatusCompleted  StageStatus = "completed"  // 已完成
	StageStatusFailed     StageStatus = "failed"     // 失败
)

// 报告生成阶段常量（与 task.Stage 保持一致）
// 注意：所有业务类型的阶段都从 1 开始，通过 record_id 关联业务类型
const (
	// 核心摘要报告阶段（1-3）
	StageGenerateCompanyInfo     = 1 // 生成公司信息
	StageGenerateIndustryInfo    = 2 // 生成行业信息
	StageGenerateInvestmentLogic = 3 // 生成投资逻辑

	// 深度研究报告阶段（1-5）
	StageDeepBasicInfo        = 1 // 收集基础信息
	StageDeepIndustryAnalysis = 2 // 生成行业分析
	StageDeepCompanyAnalysis  = 3 // 生成公司分析
	StageDeepInvestmentAdvice = 4 // 生成投资建议
	StageDeepSummary          = 5 // 生成摘要

	// 营销机会分析阶段（1-3）
	StageMarketingIdentifyPainPoints = 1 // Stage 1: 获取信息并识别痛点
	StageMarketingMatchPainPoints    = 2 // Stage 2: 匹配痛点库
	StageMarketingGenerateReport     = 3 // Stage 3: 生成营销报告

)

// GenerationStage 生成阶段（通用于所有业务类型）
type GenerationStage struct {
	ID           uint        `gorm:"primarykey" json:"id"`
	RecordID     string      `gorm:"type:varchar(36);not null;index:idx_record_id" json:"record_id"`
	StageOrder   int         `gorm:"not null;index:idx_stage_order" json:"stage_order"`
	Status       StageStatus `gorm:"type:varchar(20);not null;default:pending;index:idx_status" json:"status"`
	RetryCount   int         `gorm:"not null;default:0" json:"retry_count"`
	ErrorMessage string      `gorm:"type:text" json:"error_message,omitempty"`
	LastError    string      `gorm:"type:text" json:"last_error,omitempty"`
	StartedAt    *time.Time  `json:"started_at,omitempty"`
	CompletedAt  *time.Time  `json:"completed_at,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

func (GenerationStage) TableName() string {
	return "zx_generation_stages"
}

// GetStageName 根据阶段顺序获取阶段名称
// 注意：由于所有业务类型的阶段都从1开始，此函数只返回通用描述
// 如需详细阶段名称，需要结合 history_records.type 判断业务类型
func (s *GenerationStage) GetStageName() string {
	return GetStageNameByOrder(s.StageOrder)
}

// GetStageNameByOrder 根据阶段顺序获取阶段名称（通用描述）
// 如需详细阶段名称，需要结合业务类型判断
func GetStageNameByOrder(order int) string {
	return fmt.Sprintf("Stage %d", order)
}
