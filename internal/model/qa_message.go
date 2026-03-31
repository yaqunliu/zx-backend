package model

import "time"

// QAMessage 问答消息（问答成对存储）
type QAMessage struct {
	ID                 uint      `gorm:"primarykey" json:"id"`
	ConversationID     string    `gorm:"type:varchar(36);not null;index:idx_conversation_id" json:"conversation_id"`
	UserQuestion       string    `gorm:"type:text;not null" json:"user_question"`                 // 用户问题
	IsFinancialRelated bool      `gorm:"type:tinyint(1);not null" json:"is_financial_related"`    // 是否金融相关
	AssistantAnswer    string    `gorm:"type:text;not null" json:"assistant_answer"`              // AI 回答
	PreviousResponseID string    `gorm:"type:varchar(100)" json:"previous_response_id,omitempty"` // GPT response ID
	IsComplete         bool      `gorm:"type:tinyint(1);not null;default:0" json:"is_complete"`   // 是否完整
	RetryCount         int       `gorm:"type:int;not null;default:0" json:"retry_count"`          // 重试次数
	ErrorMessage       string    `gorm:"type:text" json:"error_message,omitempty"`                // 错误信息
	CreatedAt          time.Time `gorm:"index:idx_created_at" json:"created_at"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (QAMessage) TableName() string {
	return "zx_qa_messages"
}
