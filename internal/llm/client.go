package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"zx-backend/internal/model"
)

// Client LLM客户端接口
type Client interface {
	// 核心摘要相关方法
	GenerateCompanyInfo(ctx context.Context, stockCode, stockName string) (companyData *model.CompanyData, err error)
	GenerateIndustryInfo(ctx context.Context, stockCode, stockName string, companyData *model.CompanyData) (industryData *model.IndustryData, err error)
	GenerateInvestmentLogic(ctx context.Context, stockCode, stockName string, companyData *model.CompanyData, industryData *model.IndustryData) (investmentLogic *model.InvestmentLogic, coreFeatures []model.CoreFeature, err error)

	// 深度研究报告相关方法
	GenerateDeepIndustryAnalysis(ctx context.Context, stockCode, stockName string) (industryAnalysis *model.DeepIndustryAnalysis, err error)
	GenerateDeepCompanyAnalysis(ctx context.Context, stockCode, stockName string, basicInfo *model.DeepBasicInfo, industryAnalysis *model.DeepIndustryAnalysis) (companyAnalysis *model.DeepCompanyAnalysis, err error)
	GenerateDeepInvestmentAdvice(ctx context.Context, stockCode, stockName string, industryAnalysis *model.DeepIndustryAnalysis, companyAnalysis *model.DeepCompanyAnalysis) (investmentAdvice *model.DeepInvestmentAdvice, err error)
	GenerateDeepReportSummary(ctx context.Context, stockCode, stockName string, industryAnalysis *model.DeepIndustryAnalysis, companyAnalysis *model.DeepCompanyAnalysis, investmentAdvice *model.DeepInvestmentAdvice) (summary *model.DeepSummary, err error)

	// 智能问答相关方法
	CheckFinancialQuestion(ctx context.Context, question, conversationSubject string, conversationHistory []string) (isFinancial bool, err error)
	SummarizeReportContext(ctx context.Context, reportData interface{}, reportType model.ReportType, userQuestion string) (summary string, err error)
	GenerateQAResponse(ctx context.Context, question string, systemPrompt string, previousResponseID string) (response *QAResponse, err error)
	GenerateTitle(ctx context.Context, userQuestion string) (title string, err error)

	// 营销机会分析相关方法
	GenerateMarketingOpportunity(ctx context.Context, stockCode, stockName string, executives interface{}, painPoints interface{}, reportSummary string) (result *model.MarketingOpportunityOutput, err error)

	// 营销机会分析 - 3个阶段的独立方法
	IdentifyPainPoints(ctx context.Context, stockCode, stockName string, executives interface{}, painPoints interface{}, reportSummary string) (*model.IdentifiedPainPoints, error)
	MatchPainPointDatabase(ctx context.Context, identifiedPainPoints *model.IdentifiedPainPoints, painPoints interface{}) (*model.PainPointMatchingResult, error)
	GenerateFinalOpportunities(ctx context.Context, stockCode, stockName string, executives interface{}, matchingResult *model.PainPointMatchingResult, painPoints interface{}, reportSummary string) (*model.MarketingOpportunityOutput, error)
}

// llmClient 基于 LLM 的客户端实现，封装业务逻辑
type llmClient struct {
	sirayClient *SirayClient
}

// NewLLMClient 创建基于 Siray 的 LLM 客户端
func NewLLMClient(apiKey, modelID string) (Client, error) {
	sirayClient, err := NewSirayClient(apiKey, modelID)
	if err != nil {
		return nil, err
	}

	return &llmClient{
		sirayClient: sirayClient,
	}, nil
}

// AnnualReportResponse Python 脚本返回的年报数据结构
type AnnualReportResponse struct {
	Success          bool   `json:"success"`
	Title            string `json:"title"`
	AnnouncementTime string `json:"announcement_time"`
	MarkdownContent  string `json:"markdown_content"`
	PDFUrl           string `json:"pdf_url"`
	PageUrl          string `json:"page_url"`
	Error            string `json:"error"`
}

// findProjectRoot 从当前目录向上查找包含 go.mod 的目录
func findProjectRoot(startPath string) string {
	dir := startPath
	for {
		// 检查当前目录是否包含 go.mod 文件
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}

		// 获取父目录
		parent := filepath.Dir(dir)
		// 如果已经到达根目录，停止查找
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// fetchAnnualReport 调用 Python 脚本获取年报 Markdown 内容
func (c *llmClient) fetchAnnualReport(stockCode string) (*AnnualReportResponse, error) {
	// 执行 Python 脚本
	cmd := exec.Command("python3", "scripts/fetch_annual_report.py", stockCode)

	// 设置工作目录为项目根目录，确保相对路径正确
	// 通过查找 go.mod 文件确定项目根目录
	if wd, err := os.Getwd(); err == nil {
		// 尝试找到项目根目录（包含 go.mod 文件的目录）
		projectRoot := findProjectRoot(wd)
		if projectRoot != "" {
			cmd.Dir = projectRoot
		}
	}

	// 分别捕获 stdout 和 stderr
	var stdout, stderr []byte
	var stdoutErr, stderrErr error

	// 使用 StdoutPipe 和 StderrPipe 分别捕获输出
	stdoutPipe, _ := cmd.StdoutPipe()
	stderrPipe, _ := cmd.StderrPipe()

	// 启动命令
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start python script failed: %w", err)
	}

	// 读取输出
	stdout, stdoutErr = io.ReadAll(stdoutPipe)
	stderr, stderrErr = io.ReadAll(stderrPipe)

	// 等待命令完成
	err := cmd.Wait()

	// 打印 stderr 用于调试（警告和进度信息）
	if len(stderr) > 0 {
		fmt.Printf("[Python stderr]: %s\n", string(stderr[:min(200, len(stderr))]))
	}

	// 如果命令执行失败
	if err != nil {
		return nil, fmt.Errorf("execute python script failed: %w, stderr: %s", err, string(stderr))
	}

	// 检查读取是否出错
	if stdoutErr != nil {
		return nil, fmt.Errorf("read stdout failed: %w", stdoutErr)
	}
	if stderrErr != nil {
		return nil, fmt.Errorf("read stderr failed: %w", stderrErr)
	}

	// 打印原始 stdout 用于调试
	fmt.Printf("Python script stdout (first 300 chars): %s\n", string(stdout[:min(300, len(stdout))]))

	// 解析 JSON 输出（只解析 stdout）
	var response AnnualReportResponse
	if err := json.Unmarshal(stdout, &response); err != nil {
		return nil, fmt.Errorf("parse script output failed: %w, raw output (first 300 chars): %s", err, string(stdout[:min(300, len(stdout))]))
	}

	// 检查是否成功获取年报
	if !response.Success {
		return nil, fmt.Errorf("fetch annual report failed: %s", response.Error)
	}

	return &response, nil
}
