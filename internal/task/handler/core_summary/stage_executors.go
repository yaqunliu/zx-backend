package core_summary

import (
	"context"
	"fmt"
	"zx-backend/internal/llm"
	"zx-backend/internal/model"
	"zx-backend/internal/task"
	"zx-backend/pkg/utils"

	"gorm.io/gorm"
)

// Stage1Executor 阶段1执行器：生成公司基本面和高管信息
type Stage1Executor struct{}

func (e *Stage1Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.CoreSummaryPayload, llmClient llm.Client) error {
	// 调用LLM生成公司基本面
	companyData, err := llmClient.GenerateCompanyInfo(ctx, payload.StockCode, payload.StockName)
	if err != nil {
		return fmt.Errorf("generate company info failed: %w", err)
	}

	// 获取财务指标数据
	keyIndicators, err := utils.FetchFinancialIndicators(ctx, payload.StockCode)
	if err != nil {
		// 记录错误但不中断流程
		fmt.Printf("fetch financial indicators failed: %v\n", err)
	}
	// 将财务指标添加到公司数据中
	if companyData != nil {
		companyData.KeyIndicators = keyIndicators
	}

	// 从东方财富API获取高管信息
	executives, err := utils.FetchExecutivesFromEastmoney(ctx, payload.StockCode)
	if err != nil {
		return fmt.Errorf("fetch executives from eastmoney failed: %w", err)
	}

	// 构建 OtherData
	otherData := &model.OtherData{
		Executives: executives,
	}

	// 保存数据 - 使用struct更新以确保GORM正确应用JSON serializer
	if err := tx.Model(&model.ReportCoreSummary{}).
		Where("report_id = ?", payload.ReportUUID).
		Updates(&model.ReportCoreSummary{
			CompanyData: companyData,
			OtherData:   otherData,
		}).Error; err != nil {
		return fmt.Errorf("save company data failed: %w", err)
	}

	return nil
}

// Stage2Executor 阶段2执行器：生成行业基本面信息
type Stage2Executor struct{}

func (e *Stage2Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.CoreSummaryPayload, llmClient llm.Client) error {
	// 读取阶段1的公司数据
	var reportData model.ReportCoreSummary
	if err := tx.Where("report_id = ?", payload.ReportUUID).First(&reportData).Error; err != nil {
		return fmt.Errorf("get report data failed: %w", err)
	}

	// 确保公司数据存在
	if reportData.CompanyData == nil {
		return fmt.Errorf("company data not found, stage 1 may have failed")
	}

	// 调用LLM生成行业基本面信息，传入公司数据作为上下文
	industryData, err := llmClient.GenerateIndustryInfo(ctx, payload.StockCode, payload.StockName, reportData.CompanyData)
	if err != nil {
		return fmt.Errorf("generate industry info failed: %w", err)
	}

	// 保存数据 - 使用struct更新以确保GORM正确应用JSON serializer
	if err := tx.Model(&model.ReportCoreSummary{}).
		Where("report_id = ?", payload.ReportUUID).
		Updates(&model.ReportCoreSummary{
			IndustryData: industryData,
		}).Error; err != nil {
		return fmt.Errorf("save industry data failed: %w", err)
	}

	return nil
}

// Stage3Executor 阶段3执行器：生成投资逻辑和核心特征
type Stage3Executor struct{}

func (e *Stage3Executor) Execute(ctx context.Context, tx *gorm.DB, payload *task.CoreSummaryPayload, llmClient llm.Client) error {
	// 读取前两个阶段的结果
	var reportData model.ReportCoreSummary
	if err := tx.Where("report_id = ?", payload.ReportUUID).First(&reportData).Error; err != nil {
		return fmt.Errorf("get report data failed: %w", err)
	}

	// 调用LLM生成投资逻辑和核心特征
	investmentLogic, coreFeatures, err := llmClient.GenerateInvestmentLogic(
		ctx,
		payload.StockCode,
		payload.StockName,
		reportData.CompanyData,
		reportData.IndustryData,
	)
	if err != nil {
		return fmt.Errorf("generate investment logic failed: %w", err)
	}

	// 合并核心特征到other_data
	otherData := reportData.OtherData
	if otherData == nil {
		otherData = &model.OtherData{}
	}
	otherData.CoreFeatures = coreFeatures

	// 保存数据 - 使用struct更新以确保GORM正确应用JSON serializer
	if err := tx.Model(&model.ReportCoreSummary{}).
		Where("report_id = ?", payload.ReportUUID).
		Updates(&model.ReportCoreSummary{
			InvestmentLogic: investmentLogic,
			OtherData:       otherData,
		}).Error; err != nil {
		return fmt.Errorf("save investment logic failed: %w", err)
	}

	return nil
}
