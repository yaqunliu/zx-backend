package deep_research

import (
	"context"
	"fmt"
	"zx-backend/internal/llm"
	"zx-backend/internal/model"
	"zx-backend/internal/task"
	"zx-backend/pkg/utils"

	"gorm.io/gorm"
)

// ========== Stage 1: 收集基础信息 ==========

// Stage1Executor 阶段1执行器：收集基础信息（不调用LLM）
type Stage1Executor struct{}

func (e *Stage1Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.DeepResearchPayload, llmClient llm.Client) error {
	// 从东方财富API获取高管信息
	executives, err := utils.FetchExecutivesFromEastmoney(ctx, payload.StockCode)
	if err != nil {
		return fmt.Errorf("fetch executives from eastmoney failed: %w", err)
	}

	// 构建 BasicInfo
	basicInfo := &model.DeepBasicInfo{
		StockName:  payload.StockName,
		Executives: executives,
	}

	// 保存数据
	if err := tx.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", payload.ReportUUID).
		Updates(&model.ReportDeepResearch{
			BasicInfo: basicInfo,
		}).Error; err != nil {
		return fmt.Errorf("save basic info failed: %w", err)
	}

	return nil
}

// ========== Stage 2: 生成行业分析 ==========

// Stage2Executor 阶段2执行器：生成行业分析
type Stage2Executor struct{}

func (e *Stage2Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.DeepResearchPayload, llmClient llm.Client) error {
	// 调用LLM生成行业分析
	industryAnalysis, err := llmClient.GenerateDeepIndustryAnalysis(ctx, payload.StockCode, payload.StockName)
	if err != nil {
		return fmt.Errorf("generate deep industry analysis failed: %w", err)
	}

	// 保存数据
	if err := tx.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", payload.ReportUUID).
		Updates(&model.ReportDeepResearch{
			IndustryAnalysis: industryAnalysis,
		}).Error; err != nil {
		return fmt.Errorf("save industry analysis failed: %w", err)
	}

	return nil
}

// ========== Stage 3: 生成公司分析 ==========

// Stage3Executor 阶段3执行器：生成公司分析
type Stage3Executor struct{}

func (e *Stage3Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.DeepResearchPayload, llmClient llm.Client) error {
	// 读取前面阶段的结果
	var reportData model.ReportDeepResearch
	if err := tx.Where("report_id = ?", payload.ReportUUID).First(&reportData).Error; err != nil {
		return fmt.Errorf("get report data failed: %w", err)
	}

	// 确保基础信息和行业分析存在
	if reportData.BasicInfo == nil {
		return fmt.Errorf("basic info not found, stage 1 may have failed")
	}
	if reportData.IndustryAnalysis == nil {
		return fmt.Errorf("industry analysis not found, stage 2 may have failed")
	}

	// 调用LLM生成公司分析
	companyAnalysis, err := llmClient.GenerateDeepCompanyAnalysis(
		ctx,
		payload.StockCode,
		payload.StockName,
		reportData.BasicInfo,
		reportData.IndustryAnalysis,
	)
	if err != nil {
		return fmt.Errorf("generate deep company analysis failed: %w", err)
	}

	// 保存数据
	if err := tx.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", payload.ReportUUID).
		Updates(&model.ReportDeepResearch{
			CompanyAnalysis: companyAnalysis,
		}).Error; err != nil {
		return fmt.Errorf("save company analysis failed: %w", err)
	}

	return nil
}

// ========== Stage 4: 生成投资建议 ==========

// Stage4Executor 阶段4执行器：生成投资建议
type Stage4Executor struct{}

func (e *Stage4Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.DeepResearchPayload, llmClient llm.Client) error {
	// 读取前面阶段的结果
	var reportData model.ReportDeepResearch
	if err := tx.Where("report_id = ?", payload.ReportUUID).First(&reportData).Error; err != nil {
		return fmt.Errorf("get report data failed: %w", err)
	}

	// 确保行业分析和公司分析存在
	if reportData.IndustryAnalysis == nil {
		return fmt.Errorf("industry analysis not found, stage 2 may have failed")
	}
	if reportData.CompanyAnalysis == nil {
		return fmt.Errorf("company analysis not found, stage 3 may have failed")
	}

	// 调用LLM生成投资建议
	investmentAdvice, err := llmClient.GenerateDeepInvestmentAdvice(
		ctx,
		payload.StockCode,
		payload.StockName,
		reportData.IndustryAnalysis,
		reportData.CompanyAnalysis,
	)
	if err != nil {
		return fmt.Errorf("generate deep investment advice failed: %w", err)
	}

	// 保存数据
	if err := tx.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", payload.ReportUUID).
		Updates(&model.ReportDeepResearch{
			InvestmentAdvice: investmentAdvice,
		}).Error; err != nil {
		return fmt.Errorf("save investment advice failed: %w", err)
	}

	return nil
}

// ========== Stage 5: 生成摘要 ==========

// Stage5Executor 阶段5执行器：生成摘要
type Stage5Executor struct{}

func (e *Stage5Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.DeepResearchPayload, llmClient llm.Client) error {
	// 读取前面所有阶段的结果
	var reportData model.ReportDeepResearch
	if err := tx.Where("report_id = ?", payload.ReportUUID).First(&reportData).Error; err != nil {
		return fmt.Errorf("get report data failed: %w", err)
	}

	// 确保所有必要数据存在
	if reportData.IndustryAnalysis == nil {
		return fmt.Errorf("industry analysis not found, stage 2 may have failed")
	}
	if reportData.CompanyAnalysis == nil {
		return fmt.Errorf("company analysis not found, stage 3 may have failed")
	}
	if reportData.InvestmentAdvice == nil {
		return fmt.Errorf("investment advice not found, stage 4 may have failed")
	}

	// 调用LLM生成摘要
	summary, err := llmClient.GenerateDeepReportSummary(
		ctx,
		payload.StockCode,
		payload.StockName,
		reportData.IndustryAnalysis,
		reportData.CompanyAnalysis,
		reportData.InvestmentAdvice,
	)
	if err != nil {
		return fmt.Errorf("generate deep report summary failed: %w", err)
	}

	// 保存数据
	if err := tx.Model(&model.ReportDeepResearch{}).
		Where("report_id = ?", payload.ReportUUID).
		Updates(&model.ReportDeepResearch{
			Summary: summary,
		}).Error; err != nil {
		return fmt.Errorf("save summary failed: %w", err)
	}

	return nil
}
