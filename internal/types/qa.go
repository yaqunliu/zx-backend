package types

import "time"

// SendMessageRequest 发送消息请求（统一接口）
type SendMessageRequest struct {
	ConversationID string `json:"conversation_id,omitempty"` // 可选：如果为空则创建新对话
	ReportID       string `json:"report_id,omitempty"`       // 可选：关联的报告ID（仅首次创建时）
	Question       string `json:"question" binding:"required,min=1,max=2000"`
}

// SendMessageResponse 发送消息响应
type SendMessageResponse struct {
	ConversationID     string    `json:"conversation_id"`
	IsNewConversation  bool      `json:"is_new_conversation"`
	MessageID          uint      `json:"message_id"`
	UserQuestion       string    `json:"user_question"`
	IsFinancialRelated bool      `json:"is_financial_related"`
	AssistantAnswer    string    `json:"assistant_answer"`
	CreatedAt          time.Time `json:"created_at"`
}

// GetConversationResponse 获取对话详情
type GetConversationResponse struct {
	ConversationID  string    `json:"conversation_id"`
	Title           string    `json:"title"`
	HasReportCtx    bool      `json:"has_report_context"`
	ContextReportID string    `json:"context_report_id,omitempty"`
	MessageCount    int64     `json:"message_count"` // 动态统计
	LastMessageAt   time.Time `json:"last_message_at"`
	CreatedAt       time.Time `json:"created_at"`
}

// GetMessagesResponse 获取消息列表
type GetMessagesResponse struct {
	Messages []QAMessageItem `json:"messages"`
}

type QAMessageItem struct {
	MessageID          uint      `json:"message_id"`
	UserQuestion       string    `json:"user_question"`
	IsFinancialRelated bool      `json:"is_financial_related"`
	AssistantAnswer    string    `json:"assistant_answer"`
	IsComplete         bool      `json:"is_complete"`
	CreatedAt          time.Time `json:"created_at"`
}
