package model

import (
	"time"

	"gorm.io/gorm"
)

// ReportType 报告类型
type ReportType string

const (
	ReportTypeCoreSummary          ReportType = "core_summary"          // 核心摘要
	ReportTypeDeepResearch         ReportType = "deep_research"         // 深度研究
	ReportTypeQA                   ReportType = "qa"                    // 智能问答
	ReportTypeMarketingOpportunity ReportType = "marketing_opportunity" // 营销机会
)

// HistoryRecordType 历史记录类型别名（更符合语义）
type HistoryRecordType = ReportType

// HistoryRecordState 历史记录状态
type HistoryRecordState string

const (
	// 报告状态
	HistoryRecordStatePending    HistoryRecordState = "pending"    // 待处理（报告）
	HistoryRecordStateProcessing HistoryRecordState = "processing" // 生成中（报告）
	HistoryRecordStateCompleted  HistoryRecordState = "completed"  // 已完成（报告）
	HistoryRecordStateFailed     HistoryRecordState = "failed"     // 失败（报告）

	// 问答对话状态
	HistoryRecordStateActive   HistoryRecordState = "active"   // 活跃（问答）
	HistoryRecordStateArchived HistoryRecordState = "archived" // 已归档（问答）
)

// 兼容旧的 ReportStatus（deprecated）
type ReportStatus = HistoryRecordState

const (
	ReportStatusPending    = HistoryRecordStatePending
	ReportStatusProcessing = HistoryRecordStateProcessing
	ReportStatusCompleted  = HistoryRecordStateCompleted
	ReportStatusFailed     = HistoryRecordStateFailed
)

// HistoryRecord 历史记录
type HistoryRecord struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	UserUUID     string         `gorm:"type:varchar(36);not null;index:idx_user_uuid" json:"user_uuid"`
	RelationID   string         `gorm:"type:varchar(36);not null;uniqueIndex:uk_relation_id" json:"relation_id"`
	Type         ReportType     `gorm:"type:varchar(50);not null;index:idx_type" json:"type"`
	Title        string         `gorm:"type:varchar(200);not null" json:"title"`
	Status       ReportStatus   `gorm:"type:varchar(20);not null;default:pending;index:idx_status" json:"status"`
	CurrentStage int            `gorm:"not null;default:0" json:"current_stage"`
	TotalStages  int            `gorm:"not null;default:0" json:"total_stages"`
	CreatedAt    time.Time      `gorm:"index:idx_created_at,idx_user_created" json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	CompletedAt  *time.Time     `json:"completed_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (HistoryRecord) TableName() string {
	return "zx_history_records"
}
