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

// CompanyInfoResponse LLM 返回的公司信息响应结构
type CompanyInfoResponse struct {
	CompanyData model.CompanyData `json:"company_data"`
	Executives  []model.Executive `json:"executives"`
}

// GenerateCompanyInfo 生成公司基本面
func (c *llmClient) GenerateCompanyInfo(ctx context.Context, stockCode, stockName string) (*model.CompanyData, error) {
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

	// 构建 user prompt，如果有年报数据则包含进去
	var userPrompt string
	if annualReportContent != "" {
		// 有年报数据，提供给 GPT
		userPrompt = fmt.Sprintf(`股票代码: %s
股票名称: %s

年报数据:
%s`, stockCode, stockName, annualReportContent)
	} else {
		// 没有年报数据，使用原有格式
		userPrompt = fmt.Sprintf("股票代码: %s\n股票名称: %s", stockCode, stockName)
	}

	systemPrompt := GetCompanyInfoPrompt(annualReportContent != "")

	responseContent, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("call LLM: %w", err)
	}

	// 解析 JSON 响应
	var response CompanyInfoResponse
	if err := json.Unmarshal([]byte(responseContent), &response); err != nil {
		return nil, fmt.Errorf("parse JSON response: %w", err)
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
		response.CompanyData.Overview.FoundedTime = utils.FormatAsDate(companyInfo.Fxxg[0].FoundDate)
	}
	if companyInfo != nil && len(companyInfo.Fxxg) > 0 && companyInfo.Fxxg[0].ListingDate != "" {
		response.CompanyData.Overview.ListedTime = utils.FormatAsDate(companyInfo.Fxxg[0].ListingDate)
	}

	return &response.CompanyData, nil
}

// GenerateIndustryInfo 生成行业基本面信息
func (c *llmClient) GenerateIndustryInfo(ctx context.Context, stockCode, stockName string, companyData *model.CompanyData) (*model.IndustryData, error) {
	// 将公司数据序列化为 JSON
	companyJSON, err := json.Marshal(companyData)
	if err != nil {
		return nil, fmt.Errorf("marshal company data: %w", err)
	}

	// 构建包含公司数据的 user prompt
	userPrompt := fmt.Sprintf(`股票代码: %s
股票名称: %s

公司基本面数据:
%s`, stockCode, stockName, string(companyJSON))

	systemPrompt := GetIndustryInfoPrompt()

	responseContent, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("call LLM: %w", err)
	}

	// 解析响应
	var response struct {
		MacroTrends   []model.MacroTrend  `json:"macro_trends"`
		MarketScale   []model.MarketScale `json:"market_scale"`
		IndustryChain model.IndustryChain `json:"industry_chain"`
		MarketShare   []model.MarketShare `json:"market_share"`
	}
	if err := json.Unmarshal([]byte(responseContent), &response); err != nil {
		return nil, fmt.Errorf("parse JSON response: %w", err)
	}

	industryData := &model.IndustryData{
		MacroTrends:   response.MacroTrends,
		MarketScale:   response.MarketScale,
		IndustryChain: response.IndustryChain,
		MarketShare:   response.MarketShare,
	}

	return industryData, nil
}

// InvestmentLogicResponse LLM 返回的投资逻辑响应结构
type InvestmentLogicResponse struct {
	InvestmentLogic model.InvestmentLogic `json:"investment_logic"`
	CoreFeatures    []model.CoreFeature   `json:"core_features"`
}

// GenerateInvestmentLogic 生成投资逻辑和核心特征
func (c *llmClient) GenerateInvestmentLogic(ctx context.Context, stockCode, stockName string, companyData *model.CompanyData, industryData *model.IndustryData) (*model.InvestmentLogic, []model.CoreFeature, error) {
	// 构建包含公司和行业数据的 user prompt
	companyJSON, err := json.Marshal(companyData)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal company data: %w", err)
	}
	industryJSON, err := json.Marshal(industryData)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal industry data: %w", err)
	}

	userPrompt := fmt.Sprintf(`股票代码: %s
股票名称: %s

公司基本面数据:
%s

行业基本面数据:
%s`, stockCode, stockName, string(companyJSON), string(industryJSON))

	systemPrompt := GetInvestmentLogicPrompt()

	responseContent, err := c.sirayClient.CallLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, nil, fmt.Errorf("call LLM: %w", err)
	}

	// 解析 JSON 响应到 InvestmentLogic 和 CoreFeatures
	var response InvestmentLogicResponse
	if err := json.Unmarshal([]byte(responseContent), &response); err != nil {
		return nil, nil, fmt.Errorf("parse JSON response: %w", err)
	}

	return &response.InvestmentLogic, response.CoreFeatures, nil
}
