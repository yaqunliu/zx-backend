package marketing_opportunity

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"zx-backend/internal/llm"
	"zx-backend/internal/model"
	"zx-backend/internal/repository"
	"zx-backend/internal/task"
	"zx-backend/pkg/utils"

	"gorm.io/gorm"
)

// PainPoint 痛点数据结构
type PainPoint struct {
	ID          string   `json:"id"`          // 序号
	Description string   `json:"description"` // 痛点描述
	Tags        []string `json:"tags"`        // Tag1-Tag5 合并的数组
	Solution    string   `json:"solution"`    // 解决方案
	Conflict    string   `json:"conflict"`    // 核心冲突
	Risk        string   `json:"risk"`        // 潜在风险
	Expectation string   `json:"expectation"` // 预期效果
}

// ========== Stage 1: 获取信息并识别痛点 ==========
type Stage1Executor struct{}

func (e *Stage1Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.MarketingOpportunityPayload, llmClient llm.Client) error {
	// 1. 获取高管信息
	executives, err := utils.FetchExecutivesFromEastmoney(ctx, payload.StockCode)
	if err != nil {
		return fmt.Errorf("获取高管信息失败: %w", err)
	}

	// 2. 加载痛点库
	painPoints, version, err := loadPainPointDatabase(tx)
	if err != nil {
		return fmt.Errorf("读取痛点库失败: %w", err)
	}

	// 3. 获取年报摘要（可选）
	var reportSummary string
	if client, ok := llmClient.(interface {
		SummarizeAnnualReportForMarketing(ctx context.Context, stockCode, stockName, content string) (string, error)
	}); ok {
		summary, err := client.SummarizeAnnualReportForMarketing(ctx, payload.StockCode, payload.StockName, "")
		if err != nil {
			fmt.Printf("警告: 获取年报摘要失败: %v\n", err)
		} else {
			reportSummary = summary
			fmt.Printf("✅ 成功获取年报摘要，长度: %d 字符\n", len(reportSummary))
		}
	}

	// 4. 调用 LLM 识别痛点（传入痛点库作为参考，但不包含 solution 和 expectation）
	identifiedPainPoints, err := llmClient.IdentifyPainPoints(ctx, payload.StockCode, payload.StockName, executives, painPoints, reportSummary)
	if err != nil {
		return fmt.Errorf("识别痛点失败: %w", err)
	}

	// 记录返回结果
	resultJSON, _ := json.MarshalIndent(identifiedPainPoints, "", "  ")
	fmt.Printf("\n========== Stage 1 结果 ==========\n")
	fmt.Printf("%s\n", string(resultJSON))
	fmt.Printf("==================================\n\n")

	// 5. 保存 Stage 1 结果
	if err := tx.Model(&model.MarketingOpportunityAnalysis{}).
		Where("analysis_id = ?", payload.AnalysisID).
		Updates(&model.MarketingOpportunityAnalysis{
			ExecutivesRaw:        executives,
			IdentifiedPainPoints: identifiedPainPoints,
			PainPointDBVersion:   version,
		}).Error; err != nil {
		return fmt.Errorf("保存Stage 1结果失败: %w", err)
	}

	return nil
}

// ========== Stage 2: 匹配痛点库 ==========
type Stage2Executor struct{}

func (e *Stage2Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.MarketingOpportunityPayload, llmClient llm.Client) error {
	// 1. 读取 Stage 1 结果
	var analysis model.MarketingOpportunityAnalysis
	if err := tx.Where("analysis_id = ?", payload.AnalysisID).First(&analysis).Error; err != nil {
		return fmt.Errorf("读取分析记录失败: %w", err)
	}

	if analysis.IdentifiedPainPoints == nil {
		return fmt.Errorf("Stage 1 数据不存在，请先执行 Stage 1")
	}

	// 2. 加载痛点库（用于匹配，不含 solution 和 expected_effect）
	painPoints, _, err := loadPainPointDatabase(tx)
	if err != nil {
		return fmt.Errorf("读取痛点库失败: %w", err)
	}

	// 3. 调用 LLM 匹配痛点
	matchingResult, err := llmClient.MatchPainPointDatabase(ctx, analysis.IdentifiedPainPoints, painPoints)
	if err != nil {
		return fmt.Errorf("匹配痛点失败: %w", err)
	}

	// 记录返回结果
	resultJSON, _ := json.MarshalIndent(matchingResult, "", "  ")
	fmt.Printf("\n========== Stage 2 结果 ==========\n")
	fmt.Printf("%s\n", string(resultJSON))
	fmt.Printf("==================================\n\n")

	// 4. 保存 Stage 2 结果
	if err := tx.Model(&model.MarketingOpportunityAnalysis{}).
		Where("analysis_id = ?", payload.AnalysisID).
		Updates(&model.MarketingOpportunityAnalysis{
			MatchedPainPoints: matchingResult,
		}).Error; err != nil {
		return fmt.Errorf("保存Stage 2结果失败: %w", err)
	}

	return nil
}

// ========== Stage 3: 生成营销报告 ==========
type Stage3Executor struct{}

func (e *Stage3Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.MarketingOpportunityPayload, llmClient llm.Client) error {
	// 1. 读取 Stage 1 和 Stage 2 结果
	var analysis model.MarketingOpportunityAnalysis
	if err := tx.Where("analysis_id = ?", payload.AnalysisID).First(&analysis).Error; err != nil {
		return fmt.Errorf("读取分析记录失败: %w", err)
	}

	if analysis.IdentifiedPainPoints == nil || analysis.MatchedPainPoints == nil {
		return fmt.Errorf("中间数据不完整，请先执行 Stage 1 和 Stage 2")
	}

	// 2. 根据 Stage 2 的匹配结果，获取 top10 痛点的完整数据（包含 solution 和 expected_effect）
	allPainPoints, _, err := loadPainPointDatabase(tx)
	if err != nil {
		return fmt.Errorf("读取痛点库失败: %w", err)
	}

	// 构建痛点 ID 到完整数据的映射
	painPointMap := make(map[string]PainPoint)
	for _, p := range allPainPoints {
		painPointMap[p.ID] = p
	}

	// 只获取 top10 匹配的痛点完整数据
	top10PainPoints := make([]PainPoint, 0, len(analysis.MatchedPainPoints.MatchedPainPoints))
	for _, matched := range analysis.MatchedPainPoints.MatchedPainPoints {
		if fullPainPoint, ok := painPointMap[matched.PainPointID]; ok {
			top10PainPoints = append(top10PainPoints, fullPainPoint)
		}
	}

	// 3. 获取年报摘要（与 Stage 1 一致的逻辑）
	var reportSummary string
	if client, ok := llmClient.(interface {
		SummarizeAnnualReportForMarketing(ctx context.Context, stockCode, stockName, content string) (string, error)
	}); ok {
		summary, err := client.SummarizeAnnualReportForMarketing(ctx, payload.StockCode, payload.StockName, "")
		if err != nil {
			fmt.Printf("警告: 获取年报摘要失败: %v\n", err)
		} else {
			reportSummary = summary
		}
	}

	// 4. 调用 LLM 生成最终报告（只传入 top10 痛点的完整数据）
	result, err := llmClient.GenerateFinalOpportunities(
		ctx,
		payload.StockCode,
		payload.StockName,
		analysis.ExecutivesRaw,
		analysis.MatchedPainPoints,
		top10PainPoints,
		reportSummary,
	)
	if err != nil {
		return fmt.Errorf("生成最终报告失败: %w", err)
	}

	// 记录返回结果
	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	fmt.Printf("\n========== Stage 3 结果 ==========\n")
	fmt.Printf("%s\n", string(resultJSON))
	fmt.Printf("==================================\n\n")

	// 5. 保存 Stage 3 结果
	now := time.Now()
	if err := tx.Model(&model.MarketingOpportunityAnalysis{}).
		Where("analysis_id = ?", payload.AnalysisID).
		Updates(&model.MarketingOpportunityAnalysis{
			CompanyProfile:              result.CompanyProfile,
			CompanyLevelOpportunities:   result.CompanyLevelOpportunities,
			ExecutiveLevelOpportunities: result.ExecutiveLevelOpportunities,
			Summary:                     result.Summary,
			Status:                      model.ReportStatusCompleted,
			CompletedAt:                 &now,
		}).Error; err != nil {
		return fmt.Errorf("保存Stage 3结果失败: %w", err)
	}

	return nil
}

// loadPainPointDatabase 从数据库读取痛点库（复用现有逻辑）
func loadPainPointDatabase(db *gorm.DB) ([]PainPoint, string, error) {
	repo := repository.NewPainPointRepository(db)
	dbPainPoints, err := repo.GetAll()
	if err != nil {
		return nil, "", err
	}

	// 转换为 LLM 使用的格式
	painPoints := make([]PainPoint, 0, len(dbPainPoints))
	for _, p := range dbPainPoints {
		tags := make([]string, 0, 6)
		if p.Tag1 != "" {
			tags = append(tags, p.Tag1)
		}
		if p.Tag2 != "" {
			tags = append(tags, p.Tag2)
		}
		if p.Tag3 != "" {
			tags = append(tags, p.Tag3)
		}
		if p.Tag4 != "" {
			tags = append(tags, p.Tag4)
		}
		if p.Tag5 != "" {
			tags = append(tags, p.Tag5)
		}
		if p.Tag6 != "" {
			tags = append(tags, p.Tag6)
		}

		painPoints = append(painPoints, PainPoint{
			ID:          p.SerialNumber,
			Description: p.Description,
			Tags:        tags,
			Solution:    p.Solution,
			Conflict:    p.CoreConflict,
			Risk:        p.PotentialRisk,
			Expectation: p.ExpectedEffect,
		})
	}

	// 计算版本（基于数据库记录数和最后更新时间）
	version := fmt.Sprintf("db_%d_records", len(dbPainPoints))
	if len(dbPainPoints) > 0 {
		version = fmt.Sprintf("db_%d_%s", len(dbPainPoints), dbPainPoints[0].UpdatedAt.Format("20060102"))
	}

	return painPoints, version, nil
}
