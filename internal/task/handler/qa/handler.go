package qa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"gorm.io/gorm"

	"zx-backend/internal/llm"
	"zx-backend/internal/model"
	"zx-backend/internal/task"
)

// QAGenerateHandler 处理 QA 消息生成任务
type QAGenerateHandler struct {
	db        *gorm.DB
	llmClient llm.Client
}

func NewQAGenerateHandler(db *gorm.DB, llmClient llm.Client) *QAGenerateHandler {
	return &QAGenerateHandler{
		db:        db,
		llmClient: llmClient,
	}
}

// Handle 处理 QA 消息生成
func (h *QAGenerateHandler) Handle(ctx context.Context, t *asynq.Task) error {
	var payload task.QAPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	// 1. 查询消息数据
	var qaMessage model.QAMessage
	if err := h.db.Where("id = ?", payload.MessageID).First(&qaMessage).Error; err != nil {
		return fmt.Errorf("get message: %w", err)
	}

	// 2. 增加重试次数（首次执行 retry_count=0，重试时会自增）
	qaMessage.RetryCount++
	h.db.Model(&qaMessage).Update("retry_count", qaMessage.RetryCount)

	// 3. 查询对话数据
	var conversation model.QAConversation
	if err := h.db.Where("conversation_id = ?", payload.ConversationID).First(&conversation).Error; err != nil {
		return fmt.Errorf("get conversation: %w", err)
	}

	// 4. 判断是否需要进行金融问题校验
	needValidation := true
	if conversation.ContextReportID != "" {
		// 如果对话关联了报告，检查这是否是第一条消息
		var messageCount int64
		h.db.Model(&model.QAMessage{}).
			Where("conversation_id = ? AND id < ?", payload.ConversationID, payload.MessageID).
			Count(&messageCount)

		// 如果是第一条消息（从报告点击过来生成的问题），不需要校验
		if messageCount == 0 {
			needValidation = false
		}
	}

	// 5. 如果需要校验，调用 gpt-4o 判断是否金融相关
	isFinancial := true
	if needValidation {
		// 获取最近 10 条用户问题作为对话历史
		var recentMessages []model.QAMessage
		h.db.Where("conversation_id = ? AND id < ?", payload.ConversationID, payload.MessageID).
			Order("created_at DESC").
			Limit(10).
			Find(&recentMessages)

		// 构建对话历史（按时间正序）
		conversationHistory := make([]string, 0, len(recentMessages))
		for i := len(recentMessages) - 1; i >= 0; i-- {
			conversationHistory = append(conversationHistory, recentMessages[i].UserQuestion)
		}

		var err error
		isFinancial, err = h.llmClient.CheckFinancialQuestion(ctx, qaMessage.UserQuestion, conversation.Title, conversationHistory)
		if err != nil {
			// 判断失败，默认当作金融问题处理
			isFinancial = true
		}

		// 如果非金融问题，返回拒绝消息
		if !isFinancial {
			refuseMessage := "你的问题不属于金融领域，本助手仅支持金融相关问题。"
			qaMessage.IsFinancialRelated = false
			qaMessage.AssistantAnswer = refuseMessage
			qaMessage.IsComplete = true
			h.db.Save(&qaMessage)

			// 更新对话最后消息时间
			h.db.Model(&model.QAConversation{}).
				Where("conversation_id = ?", payload.ConversationID).
				Update("last_message_at", gorm.Expr("NOW()"))

			return nil
		}
	}

	// 6. 构建 system prompt（包含报告总结）
	systemPrompt := llm.GetQASystemPrompt()

	// 如果有报告上下文且是第一条消息，生成报告总结
	if conversation.ContextReportID != "" && conversation.ContextSummary == "" {
		reportSummary, err := h.generateReportSummary(ctx, conversation.ContextReportID, qaMessage.UserQuestion)
		if err != nil {
			fmt.Printf("Failed to summarize report: %v\n", err)
		} else {
			// 保存总结
			conversation.ContextSummary = reportSummary
			h.db.Save(&conversation)
		}
	}

	// 将总结注入 system prompt
	if conversation.ContextSummary != "" {
		systemPrompt = systemPrompt + "\n\n【背景信息】\n" + conversation.ContextSummary
	}

	// 7. 获取上一条消息的 response_id
	var lastMessage model.QAMessage
	var previousResponseID string
	if err := h.db.Where("conversation_id = ? AND id < ?", payload.ConversationID, payload.MessageID).
		Order("created_at DESC").
		First(&lastMessage).Error; err == nil {
		previousResponseID = lastMessage.PreviousResponseID
	}

	// 8. 调用 gpt-5.2 生成回答
	qaResponse, err := h.llmClient.GenerateQAResponse(ctx, qaMessage.UserQuestion, systemPrompt, previousResponseID)
	if err != nil {
		// 如果重试次数已用尽，标记为完成
		if qaMessage.RetryCount >= task.MaxRetryCount {
			h.db.Model(&qaMessage).Updates(map[string]interface{}{
				"is_complete": true,
			})
			return nil
		}
		// 记录错误信息并返回错误以触发重试
		h.recordError(qaMessage.ID, fmt.Sprintf("Failed to generate QA response: %v", err))
		return fmt.Errorf("generate QA response: %w", err)
	}

	// 9. 更新消息数据
	qaMessage.IsFinancialRelated = true
	qaMessage.AssistantAnswer = qaResponse.Content
	qaMessage.PreviousResponseID = qaResponse.ResponseID
	qaMessage.IsComplete = true
	qaMessage.ErrorMessage = "" // 清除之前的错误信息
	if err := h.db.Save(&qaMessage).Error; err != nil {
		return fmt.Errorf("update message: %w", err)
	}

	// 10. 更新对话最后消息时间
	h.db.Model(&model.QAConversation{}).
		Where("conversation_id = ?", payload.ConversationID).
		Update("last_message_at", gorm.Expr("NOW()"))

	// 11. 如果是第一条消息且对话标题为空，生成标题
	if conversation.Title == "新对话" {
		title, err := h.generateConversationTitle(ctx, conversation.ContextReportID, qaMessage.UserQuestion)
		if err != nil {
			fmt.Printf("Failed to generate title: %v\n", err)
		} else {
			h.db.Model(&model.QAConversation{}).
				Where("conversation_id = ?", payload.ConversationID).
				Update("title", title)

			// 同步更新 history_records 表的标题
			h.db.Model(&model.HistoryRecord{}).
				Where("relation_id = ?", payload.ConversationID).
				Update("title", title)
		}
	}

	return nil
}

// generateReportSummary 生成报告摘要
func (h *QAGenerateHandler) generateReportSummary(ctx context.Context, reportID string, userQuestion string) (string, error) {
	// 1. 从 history_records 获取报告类型
	var historyRecord model.HistoryRecord
	if err := h.db.Where("relation_id = ?", reportID).First(&historyRecord).Error; err != nil {
		return "", fmt.Errorf("get history record: %w", err)
	}

	// 2. 根据报告类型加载数据
	var reportData interface{}
	var reportType model.ReportType

	switch historyRecord.Type {
	case model.ReportTypeCoreSummary:
		var report model.ReportCoreSummary
		if err := h.db.Where("report_id = ?", reportID).First(&report).Error; err != nil {
			return "", fmt.Errorf("get core summary report: %w", err)
		}
		reportData = report
		reportType = model.ReportTypeCoreSummary

	case model.ReportTypeDeepResearch:
		var report model.ReportDeepResearch
		if err := h.db.Where("report_id = ?", reportID).First(&report).Error; err != nil {
			return "", fmt.Errorf("get deep research report: %w", err)
		}
		reportData = report
		reportType = model.ReportTypeDeepResearch

	default:
		return "", fmt.Errorf("unsupported report type: %s", historyRecord.Type)
	}

	// 3. 调用 gpt-4o 总结报告
	summary, err := h.llmClient.SummarizeReportContext(ctx, reportData, reportType, userQuestion)
	if err != nil {
		return "", fmt.Errorf("summarize report: %w", err)
	}

	return summary, nil
}

// generateConversationTitle 生成对话标题
// 如果有 report_id，根据报告类型生成标题格式：${stock_name} {核心报告|深度报告}解读
// 如果没有 report_id，调用 gpt-4o 从问题总结标题
func (h *QAGenerateHandler) generateConversationTitle(ctx context.Context, contextReportID, userQuestion string) (string, error) {
	// 如果有关联的报告，根据报告类型生成标题
	if contextReportID != "" {
		return h.generateTitleFromReport(contextReportID)
	}

	// 没有报告上下文，调用 gpt-4o 从问题生成标题
	title, err := h.llmClient.GenerateTitle(ctx, userQuestion)
	if err != nil {
		// 如果生成失败，使用简单截取作为后备方案
		runes := []rune(userQuestion)
		if len(runes) > 10 {
			return string(runes[:10]) + "...", nil
		}
		return userQuestion, nil
	}
	return title, nil
}

// generateTitleFromReport 根据报告信息生成标题
// 格式：${stock_name} {核心报告|深度报告}解读
func (h *QAGenerateHandler) generateTitleFromReport(reportID string) (string, error) {
	// 1. 从 history_records 获取报告类型
	var historyRecord model.HistoryRecord
	if err := h.db.Where("relation_id = ?", reportID).First(&historyRecord).Error; err != nil {
		return "", fmt.Errorf("get history record: %w", err)
	}

	// 2. 根据报告类型获取股票名称
	var stockName string
	switch historyRecord.Type {
	case model.ReportTypeCoreSummary:
		var report model.ReportCoreSummary
		if err := h.db.Where("report_id = ?", reportID).First(&report).Error; err != nil {
			return "", fmt.Errorf("get core summary report: %w", err)
		}
		// 根据 stock_code 获取股票名称
		var stock model.Stock
		if err := h.db.Where("code = ?", report.StockCode).First(&stock).Error; err != nil {
			return "", fmt.Errorf("get stock: %w", err)
		}
		stockName = stock.Name
		return fmt.Sprintf("%s 核心报告解读", stockName), nil

	case model.ReportTypeDeepResearch:
		var report model.ReportDeepResearch
		if err := h.db.Where("report_id = ?", reportID).First(&report).Error; err != nil {
			return "", fmt.Errorf("get deep research report: %w", err)
		}
		// 从 BasicInfo 获取股票名称
		if report.BasicInfo != nil {
			stockName = report.BasicInfo.StockName
		} else {
			// 如果 BasicInfo 为空，从 stock_code 查询
			var stock model.Stock
			if err := h.db.Where("code = ?", report.StockCode).First(&stock).Error; err != nil {
				return "", fmt.Errorf("get stock: %w", err)
			}
			stockName = stock.Name
		}
		return fmt.Sprintf("%s 深度报告解读", stockName), nil

	default:
		return "", fmt.Errorf("unsupported report type: %s", historyRecord.Type)
	}
}

// recordError 记录错误信息到消息记录
func (h *QAGenerateHandler) recordError(messageID uint, errMsg string) {
	h.db.Model(&model.QAMessage{}).
		Where("id = ?", messageID).
		Updates(map[string]interface{}{
			"error_message": errMsg,
			"is_complete":   false,
		})
}
