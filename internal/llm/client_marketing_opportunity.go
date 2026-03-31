package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"zx-backend/internal/logger"
	"zx-backend/internal/model"
	"zx-backend/pkg/utils"

	"go.uber.org/zap"
)

// GenerateMarketingOpportunity 生成营销机会分析（三步流水线）
func (c *llmClient) GenerateMarketingOpportunity(
	ctx context.Context,
	stockCode, stockName string,
	executives interface{},
	painPoints interface{},
	reportSummary string,
) (*model.MarketingOpportunityOutput, error) {
	// 步骤1: 识别痛点
	fmt.Printf("\n========== 步骤1: 识别痛点 ==========\n")
	identifiedPainPoints, err := c.IdentifyPainPoints(ctx, stockCode, stockName, executives, painPoints, reportSummary)
	if err != nil {
		return nil, fmt.Errorf("步骤1失败: %w", err)
	}

	// 步骤2: 匹配痛点库
	fmt.Printf("\n========== 步骤2: 匹配痛点库 ==========\n")
	matchingResult, err := c.MatchPainPointDatabase(ctx, identifiedPainPoints, painPoints)
	if err != nil {
		return nil, fmt.Errorf("步骤2失败: %w", err)
	}

	// 步骤3: 生成最终结论
	fmt.Printf("\n========== 步骤3: 生成最终结论 ==========\n")
	result, err := c.GenerateFinalOpportunities(ctx, stockCode, stockName, executives, matchingResult, painPoints, reportSummary)
	if err != nil {
		return nil, fmt.Errorf("步骤3失败: %w", err)
	}

	return result, nil
}

// IdentifyPainPoints 步骤1: 识别痛点（公开方法）
func (c *llmClient) IdentifyPainPoints(
	ctx context.Context,
	stockCode, stockName string,
	executives interface{},
	painPoints interface{},
	reportSummary string,
) (*model.IdentifiedPainPoints, error) {
	// 创建不包含 solution 和 expectation 的痛点库供识别阶段参考
	painPointsForIdentification := createPainPointsForMatching(painPoints)

	systemPrompt := GetPainPointIdentificationSystemPrompt()
	userPrompt := BuildPainPointIdentificationUserPrompt(stockCode, stockName, executives, painPointsForIdentification, reportSummary)

	fmt.Printf("System Prompt:\n%s\n\n", systemPrompt)
	fmt.Printf("User Prompt:\n%s\n\n", userPrompt)

	responseText, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("call LLM: %w", err)
	}

	fmt.Printf("Response:\n%s\n\n", responseText)

	responseText = strings.TrimSpace(responseText)
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	var result model.IdentifiedPainPoints
	if err := json.Unmarshal([]byte(responseText), &result); err != nil {
		return nil, fmt.Errorf("parse response: %w, response: %s", err, responseText)
	}

	return &result, nil
}

// MatchPainPointDatabase 步骤2: 匹配痛点库（公开方法）
func (c *llmClient) MatchPainPointDatabase(
	ctx context.Context,
	identifiedPainPoints *model.IdentifiedPainPoints,
	painPoints interface{},
) (*model.PainPointMatchingResult, error) {
	// 创建不包含 solution 和 expected_effect 的痛点库
	painPointsForMatching := createPainPointsForMatching(painPoints)

	systemPrompt := GetPainPointMatchingSystemPrompt()
	userPrompt := BuildPainPointMatchingUserPrompt(identifiedPainPoints, painPointsForMatching)

	fmt.Printf("System Prompt:\n%s\n\n", systemPrompt)
	fmt.Printf("User Prompt:\n%s\n\n", userPrompt)

	responseText, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("call LLM: %w", err)
	}

	fmt.Printf("Response:\n%s\n\n", responseText)

	responseText = strings.TrimSpace(responseText)
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	var result model.PainPointMatchingResult
	if err := json.Unmarshal([]byte(responseText), &result); err != nil {
		return nil, fmt.Errorf("parse response: %w, response: %s", err, responseText)
	}

	return &result, nil
}

// GenerateFinalOpportunities 步骤3: 生成最终结论（公开方法）
func (c *llmClient) GenerateFinalOpportunities(
	ctx context.Context,
	stockCode, stockName string,
	executives interface{},
	matchingResult *model.PainPointMatchingResult,
	painPoints interface{},
	reportSummary string,
) (*model.MarketingOpportunityOutput, error) {
	// 根据匹配结果获取完整的痛点信息
	matchedPainPoints := getMatchedPainPointsWithFullInfo(matchingResult, painPoints)

	systemPrompt := GetFinalOpportunitySystemPrompt()
	userPrompt := BuildFinalOpportunityUserPrompt(stockCode, stockName, executives, matchedPainPoints, reportSummary)

	fmt.Printf("System Prompt:\n%s\n\n", systemPrompt)
	fmt.Printf("User Prompt:\n%s\n\n", userPrompt)

	responseText, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("call LLM: %w", err)
	}

	fmt.Printf("Response:\n%s\n\n", responseText)

	responseText = strings.TrimSpace(responseText)
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	var result model.MarketingOpportunityOutput
	if err := json.Unmarshal([]byte(responseText), &result); err != nil {
		return nil, fmt.Errorf("parse response: %w, response: %s", err, responseText)
	}

	if err := validateMarketingOpportunityOutput(&result); err != nil {
		return nil, fmt.Errorf("validate output: %w", err)
	}

	companyInfo, companyErr := utils.FetchCompanyInfoFromEastmoney(context.TODO(), stockCode)
	if companyErr != nil {
		logger.APIError("Failed to query company info from eastmoney",
			zap.Error(companyErr),
			zap.String("stockCode", stockCode),
		)
	}

	if companyInfo != nil && len(companyInfo.Jbzl) > 0 && companyInfo.Jbzl[0].OrgName != "" {
		result.CompanyProfile.CompanyName = companyInfo.Jbzl[0].OrgName
	}

	return &result, nil
}

// createPainPointsForMatching 创建不包含 solution 和 expected_effect 的痛点库
func createPainPointsForMatching(painPoints interface{}) interface{} {
	type PainPointForMatching struct {
		ID          string   `json:"id"`
		Description string   `json:"description"`
		Tags        []string `json:"tags"`
		Conflict    string   `json:"conflict"`
		Risk        string   `json:"risk"`
	}

	// 通过 JSON 序列化/反序列化来处理
	painPointsJSON, err := json.Marshal(painPoints)
	if err != nil {
		return painPoints
	}

	var painPointSlice []map[string]interface{}
	if err := json.Unmarshal(painPointsJSON, &painPointSlice); err != nil {
		return painPoints
	}

	result := make([]PainPointForMatching, 0, len(painPointSlice))
	for _, p := range painPointSlice {
		tags := []string{}
		if tagsInterface, ok := p["tags"].([]interface{}); ok {
			for _, t := range tagsInterface {
				if tagStr, ok := t.(string); ok {
					tags = append(tags, tagStr)
				}
			}
		}

		result = append(result, PainPointForMatching{
			ID:          getString(p, "id"),
			Description: getString(p, "description"),
			Tags:        tags,
			Conflict:    getString(p, "conflict"),
			Risk:        getString(p, "risk"),
		})
	}

	return result
}

// getMatchedPainPointsWithFullInfo 根据匹配结果获取完整的痛点信息（包含 confidence_score 和 matching_reason）
func getMatchedPainPointsWithFullInfo(matchingResult *model.PainPointMatchingResult, painPoints interface{}) interface{} {
	// 通过 JSON 序列化/反序列化来处理
	painPointsJSON, err := json.Marshal(painPoints)
	if err != nil {
		return painPoints
	}

	var painPointSlice []map[string]interface{}
	if err := json.Unmarshal(painPointsJSON, &painPointSlice); err != nil {
		return painPoints
	}

	// 创建 ID 到痛点的映射
	painPointMap := make(map[string]map[string]interface{})
	for _, p := range painPointSlice {
		if id, ok := p["id"].(string); ok {
			painPointMap[id] = p
		}
	}

	// 根据匹配结果获取完整痛点，并附加 confidence_score 和 matching_reason
	result := make([]map[string]interface{}, 0, len(matchingResult.MatchedPainPoints))
	for _, matched := range matchingResult.MatchedPainPoints {
		if fullPainPoint, ok := painPointMap[matched.PainPointID]; ok {
			// 创建副本，避免修改原始数据
			painPointWithConfidence := make(map[string]interface{})
			for k, v := range fullPainPoint {
				painPointWithConfidence[k] = v
			}
			// 附加步骤2的匹配信息
			painPointWithConfidence["confidence_score"] = matched.ConfidenceScore
			painPointWithConfidence["matching_reason"] = matched.MatchingReason
			result = append(result, painPointWithConfidence)
		}
	}

	return result
}

// getString 从 map 中获取字符串值
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// validateMarketingOpportunityOutput 验证输出结果
func validateMarketingOpportunityOutput(output *model.MarketingOpportunityOutput) error {
	if output.CompanyProfile == nil {
		return fmt.Errorf("company_profile cannot be nil")
	}
	// 可以添加更多验证逻辑
	return nil
}
