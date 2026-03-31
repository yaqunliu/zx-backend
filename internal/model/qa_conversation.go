package model

import (
	"time"

	"gorm.io/gorm"
)

// ConversationStatus 对话状态
type ConversationStatus string

const (
	ConversationStatusActive   ConversationStatus = "active"   // 活跃
	ConversationStatusArchived ConversationStatus = "archived" // 归档
)

// QAConversation 问答对话会话
type QAConversation struct {
	ID              uint               `gorm:"primarykey" json:"id"`
	ConversationID  string             `gorm:"type:varchar(36);not null;uniqueIndex:uk_conversation_id" json:"conversation_id"`
	UserUUID        string             `gorm:"type:varchar(36);not null;index:idx_user_uuid" json:"user_uuid"`
	Title           string             `gorm:"type:varchar(200)" json:"title,omitempty"`
	ContextReportID string             `gorm:"type:varchar(36);index:idx_context_report_id" json:"context_report_id,omitempty"`
	ContextSummary  string             `gorm:"type:text" json:"context_summary,omitempty"` // 报告总结，首次生成后存储
	Status          ConversationStatus `gorm:"type:varchar(20);not null;default:active;index:idx_status" json:"status"`
	LastMessageAt   *time.Time         `json:"last_message_at,omitempty"`
	CreatedAt       time.Time          `gorm:"index:idx_user_created" json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
	DeletedAt       gorm.DeletedAt     `gorm:"index" json:"-"`
}

func (QAConversation) TableName() string {
	return "zx_qa_conversations"
}
