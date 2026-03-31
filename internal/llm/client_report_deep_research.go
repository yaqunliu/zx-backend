package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"zx-backend/internal/logger"
	"zx-backend/internal/model"
	"zx-backend/pkg/utils"

	"go.uber.org/zap"
)

// GenerateDeepIndustryAnalysis 生成深度研究报告-行业分析（Stage 2）
func (c *llmClient) GenerateDeepIndustryAnalysis(ctx context.Context, stockCode, stockName string) (*model.DeepIndustryAnalysis, error) {
	systemPrompt := GetDeepIndustryAnalysisPrompt()
	userPrompt := fmt.Sprintf("股票代码: %s\n股票名称: %s", stockCode, stockName)

	responseContent, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("call LLM: %w", err)
	}

	// 解析 JSON 响应
	var industryAnalysis model.DeepIndustryAnalysis
	if err := json.Unmarshal([]byte(responseContent), &industryAnalysis); err != nil {
		return nil, fmt.Errorf("parse JSON response: %w", err)
	}

	return &industryAnalysis, nil
}

// GenerateDeepCompanyAnalysis 生成深度研究报告-公司分析（Stage 3）
func (c *llmClient) GenerateDeepCompanyAnalysis(ctx context.Context, stockCode, stockName string, basicInfo *model.DeepBasicInfo, industryAnalysis *model.DeepIndustryAnalysis) (*model.DeepCompanyAnalysis, error) {
	annualReport, err := c.fetchAnnualReport(stockCode)
	var annualReportContent string
	if err != nil {
		// 如果获取年报失败，打印详细的警告信息但继续执行
		fmt.Printf("⚠️  警告: 获取年报失败\n")
		fmt.Printf("   错误详情: %v\n", err)
		fmt.Printf("   将使用不带年报数据的模式继续生成报告\n")
		annualReportContent = ""
	} else {
		fmt.Printf("✅ 成功获取年报\n")
		fmt.Printf("   标题: %s\n", annualReport.Title)
		fmt.Printf("   公告时间: %s\n", annualReport.AnnouncementTime)
		fmt.Printf("   PDF URL: %s\n", annualReport.PDFUrl)
		fmt.Printf("   内容长度: %d 字符\n", len(annualReport.MarkdownContent))
		annualReportContent = annualReport.MarkdownContent
	}

	// 构建包含基础信息和行业分析的 user prompt
	basicInfoJSON, err := json.Marshal(basicInfo)
	if err != nil {
		return nil, fmt.Errorf("marshal basic info: %w", err)
	}
	industryJSON, err := json.Marshal(industryAnalysis)
	if err != nil {
		return nil, fmt.Errorf("marshal industry analysis: %w", err)
	}

	// 构建 user prompt，如果有年报数据则包含进去
	var userPrompt string
	if annualReportContent != "" {
		// 有年报数据，提供给 GPT
		userPrompt = fmt.Sprintf(`股票代码: %s
股票名称: %s

基础信息:
%s

行业分析:
%s

年报数据:
%s`, stockCode, stockName, string(basicInfoJSON), string(industryJSON), annualReportContent)
	} else {
		// 没有年报数据，使用原有格式
		userPrompt = fmt.Sprintf(`股票代码: %s
股票名称: %s

基础信息:
%s

行业分析:
%s`, stockCode, stockName, string(basicInfoJSON), string(industryJSON))
	}

	systemPrompt := GetDeepCompanyAnalysisPrompt(annualReportContent != "")

	responseContent, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("call LLM: %w", err)
	}

	// 解析 JSON 响应
	var companyAnalysis model.DeepCompanyAnalysis
	if err := json.Unmarshal([]byte(responseContent), &companyAnalysis); err != nil {
		return nil, fmt.Errorf("parse JSON response: %w", err)
	}

	if annualReport != nil {
		companyAnalysis.AnnualReportTitle = annualReport.Title
		companyAnalysis.AnnualReportPDFUrl = annualReport.PDFUrl
	}

	// 固定公司成立时间
	companyInfo, companyErr := utils.FetchCompanyInfoFromEastmoney(context.TODO(), stockCode)
	if companyErr != nil {
		logger.APIError("Failed to query company info from eastmoney",
			zap.Error(companyErr),
			zap.String("stockCode", stockCode),
		)
	}
	if companyInfo != nil && len(companyInfo.Fxxg) > 0 && companyInfo.Fxxg[0].FoundDate != "" {
		if companyAnalysis.CompanyOverview == nil {
			companyAnalysis.CompanyOverview = &model.DeepCompanyOverview{}
		}
		companyAnalysis.CompanyOverview.FoundingTime = utils.FormatAsDate(companyInfo.Fxxg[0].FoundDate)
	}

	return &companyAnalysis, nil
}

// GenerateDeepInvestmentAdvice 生成深度研究报告-投资建议（Stage 4）
func (c *llmClient) GenerateDeepInvestmentAdvice(ctx context.Context, stockCode, stockName string, industryAnalysis *model.DeepIndustryAnalysis, companyAnalysis *model.DeepCompanyAnalysis) (*model.DeepInvestmentAdvice, error) {
	// 构建包含行业分析和公司分析的 user prompt
	industryJSON, err := json.Marshal(industryAnalysis)
	if err != nil {
		return nil, fmt.Errorf("marshal industry analysis: %w", err)
	}
	companyJSON, err := json.Marshal(companyAnalysis)
	if err != nil {
		return nil, fmt.Errorf("marshal company analysis: %w", err)
	}

	userPrompt := fmt.Sprintf(`股票代码: %s
股票名称: %s

行业分析:
%s

公司分析:
%s`, stockCode, stockName, string(industryJSON), string(companyJSON))

	systemPrompt := GetDeepInvestmentAdvicePrompt()

	responseContent, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("call LLM: %w", err)
	}

	// 解析 JSON 响应
	var investmentAdvice model.DeepInvestmentAdvice
	if err := json.Unmarshal([]byte(responseContent), &investmentAdvice); err != nil {
		return nil, fmt.Errorf("parse JSON response: %w", err)
	}

	return &investmentAdvice, nil
}

// GenerateDeepReportSummary 生成深度研究报告-摘要（Stage 5）
func (c *llmClient) GenerateDeepReportSummary(ctx context.Context, stockCode, stockName string, industryAnalysis *model.DeepIndustryAnalysis, companyAnalysis *model.DeepCompanyAnalysis, investmentAdvice *model.DeepInvestmentAdvice) (*model.DeepSummary, error) {
	// 构建包含所有分析结果的 user prompt
	industryJSON, err := json.Marshal(industryAnalysis)
	if err != nil {
		return nil, fmt.Errorf("marshal industry analysis: %w", err)
	}
	companyJSON, err := json.Marshal(companyAnalysis)
	if err != nil {
		return nil, fmt.Errorf("marshal company analysis: %w", err)
	}
	investmentJSON, err := json.Marshal(investmentAdvice)
	if err != nil {
		return nil, fmt.Errorf("marshal investment advice: %w", err)
	}

	userPrompt := fmt.Sprintf(`股票代码: %s
股票名称: %s

行业分析:
%s

公司分析:
%s

投资建议:
%s`, stockCode, stockName, string(industryJSON), string(companyJSON), string(investmentJSON))

	systemPrompt := GetDeepSummaryPrompt()

	responseContent, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("call LLM: %w", err)
	}

	// 解析 JSON 响应
	var summary model.DeepSummary
	if err := json.Unmarshal([]byte(responseContent), &summary); err != nil {
		return nil, fmt.Errorf("parse JSON response: %w", err)
	}

	return &summary, nil
}
