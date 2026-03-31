package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"zx-backend/internal/model"
)

// QAResponse 问答响应
type QAResponse struct {
	Content    string // 回答内容（不包含 reasoning）
	ResponseID string // GPT 返回的 response ID
}

// CheckFinancialQuestion 判断用户问题是否金融相关（使用 gpt-4o）
func (c *llmClient) CheckFinancialQuestion(ctx context.Context, question, conversationSubject string, conversationHistory []string) (bool, error) {
	systemPrompt := `你是一个金融问题分类器。判断用户的问题是否与金融相关。

金融相关包括：股票、基金、债券、期货、外汇、加密资产、财报分析、估值方法、宏观经济、货币政策、行业研究、投资风险等。

判断规则：
1. 如果问题本身是金融领域问题，返回 YES。
2. 如果问题本身不包含金融关键词，但明显依赖当前对话历史（如追问、比较、范围、条件等），也返回 YES。
3. 如果用户询问自我介绍（如"你是谁"、"介绍一下自己"、"你能做什么"），返回 YES。
4. 如果用户询问当前日期或时间（如"今天几号"、"现在是什么时间"、"当前日期"），返回 YES。
5. 只有在问题与当前的对话历史无明显关联，且语义已切换到其他领域时，才返回 NO。

请仅回复 "YES" 或 "NO"。`

	// 构建用户提示词，包含对话主题和历史
	var userPrompt string
	if conversationSubject != "" && conversationSubject != "新对话" {
		userPrompt = fmt.Sprintf("对话主题：%s\n\n", conversationSubject)
	}

	if len(conversationHistory) > 0 {
		historyLength := len(conversationHistory)
		userPrompt += fmt.Sprintf("用户对话历史(最近%d条)：\n", historyLength)
		for i, historyQ := range conversationHistory {
			userPrompt += fmt.Sprintf("%d. %s\n", i+1, historyQ)
		}
		userPrompt += fmt.Sprintf("\n当前问题：%s", question)
	} else {
		userPrompt += fmt.Sprintf("当前问题：%s", question)
	}

	// 使用 gpt-4o，无需 reasoning（简单分类任务）
	responseContent, err := c.sirayClient.CallGPT4o(ctx, systemPrompt, userPrompt)
	if err != nil {
		return false, fmt.Errorf("call GPT-4o: %w", err)
	}

	// 判断响应中是否包含 "YES"
	responseUpper := strings.ToUpper(strings.TrimSpace(responseContent))
	isFinancial := strings.Contains(responseUpper, "YES")

	return isFinancial, nil
}

// SummarizeReportContext 使用 gpt-4o 总结报告内容（基于用户问题）
func (c *llmClient) SummarizeReportContext(ctx context.Context, reportData interface{}, reportType model.ReportType, userQuestion string) (string, error) {
	// 1. 将报告数据序列化为 JSON
	reportJSON, err := json.MarshalIndent(reportData, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal report data: %w", err)
	}

	// 2. 构建总结提示词
	reportTypeName := map[model.ReportType]string{
		model.ReportTypeCoreSummary:  "核心摘要报告",
		model.ReportTypeDeepResearch: "深度研究报告",
	}

	systemPrompt := fmt.Sprintf(`你是一个专业的金融报告总结助手。

用户即将提出一个关于%s的问题，请根据用户的问题，从以下报告数据中提取相关信息，生成一个简明扼要的总结。

总结要求：
1. 只提取与用户问题相关的内容
2. 保持数据的准确性，不要编造信息
3. 总结要简洁，控制在 500 字以内
4. 如果报告中没有相关信息，明确说明
5. 保留关键数字和数据

用户问题：
%s

报告数据：
%s`, reportTypeName[reportType], userQuestion, string(reportJSON))

	userPrompt := "请生成总结。"

	// 3. 调用 gpt-4o（不需要推理，速度快）
	summary, err := c.sirayClient.CallGPT4o(ctx, systemPrompt, userPrompt)
	if err != nil {
		return "", fmt.Errorf("call GPT-4o: %w", err)
	}

	if strings.TrimSpace(summary) == "" {
		return "", fmt.Errorf("no summary generated")
	}

	return summary, nil
}

// GenerateQAResponse 生成问答回复（使用 gpt-5.2，带 previous_response_id）
func (c *llmClient) GenerateQAResponse(ctx context.Context, question string, systemPrompt string, previousResponseID string) (*QAResponse, error) {
	// 调用 gpt-5.2 生成回答（非流式）
	responseContent, responseID, err := c.sirayClient.CallGPT5WithContext(ctx, systemPrompt, question, previousResponseID)
	if err != nil {
		return nil, fmt.Errorf("call GPT-5.2: %w", err)
	}

	if strings.TrimSpace(responseContent) == "" {
		return nil, fmt.Errorf("no response generated")
	}

	return &QAResponse{
		Content:    responseContent,
		ResponseID: responseID,
	}, nil
}

// GenerateTitle 使用 gpt-4o 生成对话标题
func (c *llmClient) GenerateTitle(ctx context.Context, userQuestion string) (string, error) {
	systemPrompt := `你是一个标题生成助手。根据用户的问题，生成一个简短的标题（8-12 个字）。

要求：
1. 标题要能概括问题的核心内容
2. 不要使用标点符号
3. 不要使用引号
4. 直接输出标题，不要其他内容

示例：
问题："贵州茅台的投资逻辑是什么？"
标题：贵州茅台投资逻辑

问题："如何分析一家公司的财务报表？"
标题：公司财务报表分析`

	userPrompt := userQuestion

	// 使用 gpt-4o（不需要推理，速度快）
	title, err := c.sirayClient.CallGPT4o(ctx, systemPrompt, userPrompt)
	if err != nil {
		return "", fmt.Errorf("call GPT-4o: %w", err)
	}

	title = strings.TrimSpace(title)
	if title == "" {
		// 如果生成失败，使用简单截取作为后备方案
		runes := []rune(userQuestion)
		if len(runes) > 10 {
			return string(runes[:10]) + "...", nil
		}
		return userQuestion, nil
	}

	return title, nil
}
