package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"zx-backend/internal/model"
)

// HTTPClient 可复用的HTTP客户端配置
var defaultHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
}

// doHTTPRequest 执行HTTP GET请求并返回响应体
func doHTTPRequest(ctx context.Context, url string) ([]byte, error) {
	// 创建请求
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	// 设置请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	// 发送请求
	resp, err := defaultHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body failed: %w", err)
	}

	return body, nil
}

// formatFloat 格式化浮点数指针为字符串
func formatFloat(f *float64) string {
	if f == nil {
		return "nil"
	}
	return fmt.Sprintf("%.2f", *f)
}

// GetMarketCode 根据股票代码获取市场代码
func GetMarketCode(stockCode string) string {
	// 去除可能的前缀
	code := strings.TrimPrefix(stockCode, "SH")
	code = strings.TrimPrefix(code, "SZ")

	if len(code) == 0 {
		return ""
	}

	// 6开头的是上海市场
	if code[0] == '6' {
		return "SH"
	}
	// 0或3开头的是深圳市场
	if code[0] == '0' || code[0] == '3' {
		return "SZ"
	}

	return ""
}

// eastmoneyExecutiveResponse 东方财富高管信息API响应结构
type eastmoneyExecutiveResponse struct {
	Gglb []struct {
		PersonName       string `json:"PERSON_NAME"`        // 姓名
		Position         string `json:"POSITION"`           // 职务
		PositionTypeCode string `json:"POSITION_TYPE_CODE"` // 职位类型代码
		Age              string `json:"AGE"`                // 年龄（字符串格式）
		Sex              string `json:"SEX"`                // 性别
		HighDegree       string `json:"HIGH_DEGREE"`        // 学历
		Resume           string `json:"RESUME"`             // 简历
		Salary           *int   `json:"SALARY"`             // 薪酬（可能为null）
		HoldNum          *int64 `json:"HOLD_NUM"`           // 持股数（可能为null）
		IncumbentTime    string `json:"INCUMBENT_TIME"`     // 任职时间
	} `json:"gglb"` // 高管列表
}

// FetchExecutivesFromEastmoney 从东方财富获取高管信息
// 使用API: https://emweb.securities.eastmoney.com/PC_HSF10/CompanyManagement/PageAjax?code={市场代码}{股票代码}
func FetchExecutivesFromEastmoney(ctx context.Context, stockCode string) ([]model.Executive, error) {
	// 获取市场代码
	marketCode := GetMarketCode(stockCode)
	if marketCode == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}

	// 清理股票代码，只保留数字
	cleanCode := strings.TrimPrefix(stockCode, "SH")
	cleanCode = strings.TrimPrefix(cleanCode, "SZ")

	// 构建API URL
	apiURL := fmt.Sprintf("https://emweb.securities.eastmoney.com/PC_HSF10/CompanyManagement/PageAjax?code=%s%s", marketCode, cleanCode)

	// 发送HTTP请求
	body, err := doHTTPRequest(ctx, apiURL)
	if err != nil {
		return nil, fmt.Errorf("fetch executives failed: %w", err)
	}

	// 解析JSON
	var apiResp eastmoneyExecutiveResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse response failed: %w", err)
	}

	// 转换为model.Executive结构（保存全量数据）
	executives := make([]model.Executive, 0, len(apiResp.Gglb))
	for _, exec := range apiResp.Gglb {
		// 解析年龄
		var age int
		if exec.Age != "" && exec.Age != "-" && exec.Age != "null" {
			fmt.Sscanf(exec.Age, "%d", &age)
		}

		executives = append(executives, model.Executive{
			Name:             exec.PersonName,
			Position:         exec.Position,
			PositionTypeCode: exec.PositionTypeCode,
			Age:              age,
			Sex:              exec.Sex,
			HighDegree:       exec.HighDegree,
			Resume:           exec.Resume,
			Salary:           exec.Salary,
			HoldNum:          exec.HoldNum,
			IncumbentTime:    exec.IncumbentTime,
		})
	}

	return executives, nil
}

type CompanyInfoResponse struct {
	Jbzl []struct {
		SecuCode         string  `json:"SECUCODE"`           // 证券代码
		SecurityCode     string  `json:"SECURITY_CODE"`      // 股票代码
		SecurityNameAbbr string  `json:"SECURITY_NAME_ABBR"` // 股票简称
		OrgName          string  `json:"ORG_NAME"`           // 公司名称
		OrgNameEn        string  `json:"ORG_NAME_EN"`        // 公司英文名称
		FormerName       string  `json:"FORMERNAME"`         // 曾用名
		SecurityType     string  `json:"SECURITY_TYPE"`      // 证券类型
		TradeMarket      string  `json:"TRADE_MARKET"`       // 交易市场
		IndustryCsrc1    string  `json:"INDUSTRYCSRC1"`      // 证监会行业分类
		LegalPerson      string  `json:"LEGAL_PERSON"`       // 法人代表
		Chairman         string  `json:"CHAIRMAN"`           // 董事长
		Secretary        string  `json:"SECRETARY"`          // 董秘
		OrgTel           string  `json:"ORG_TEL"`            // 公司电话
		OrgEmail         string  `json:"ORG_EMAIL"`          // 公司邮箱
		OrgWeb           string  `json:"ORG_WEB"`            // 公司网址
		Address          string  `json:"ADDRESS"`            // 办公地址
		RegAddress       string  `json:"REG_ADDRESS"`        // 注册地址
		Province         string  `json:"PROVINCE"`           // 省份
		RegCapital       float64 `json:"REG_CAPITAL"`        // 注册资本(万元)
		EmpNum           int     `json:"EMP_NUM"`            // 员工人数
		OrgProfile       string  `json:"ORG_PROFILE"`        // 公司简介
		BusinessScope    string  `json:"BUSINESS_SCOPE"`     // 经营范围
	} `json:"jbzl"` // 基本资料
	Fxxg []struct {
		FoundDate     string  `json:"FOUND_DATE"`      // 成立日期
		ListingDate   string  `json:"LISTING_DATE"`    // 上市日期
		IssuePrice    float64 `json:"ISSUE_PRICE"`     // 发行价格
		TotalIssueNum int64   `json:"TOTAL_ISSUE_NUM"` // 发行总量
		NetRaiseFunds float64 `json:"NET_RAISE_FUNDS"` // 募集资金净额
	} `json:"fxxg"` // 发行相关
}

// FetchCompanyInfoFromEastmoney 从东方财富获取公司基本信息
// 使用API: https://emweb.securities.eastmoney.com/PC_HSF10/CompanySurvey/PageAjax?code={市场代码}{股票代码}
func FetchCompanyInfoFromEastmoney(ctx context.Context, stockCode string) (*CompanyInfoResponse, error) {
	// 获取市场代码
	marketCode := GetMarketCode(stockCode)
	if marketCode == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}

	// 清理股票代码，只保留数字
	cleanCode := strings.TrimPrefix(stockCode, "SH")
	cleanCode = strings.TrimPrefix(cleanCode, "SZ")

	// 构建API URL
	apiURL := fmt.Sprintf("https://emweb.securities.eastmoney.com/PC_HSF10/CompanySurvey/PageAjax?code=%s%s", marketCode, cleanCode)

	// 发送HTTP请求
	body, err := doHTTPRequest(ctx, apiURL)
	if err != nil {
		return nil, fmt.Errorf("fetch company info failed: %w", err)
	}

	// 解析JSON
	var apiResp CompanyInfoResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse response failed: %w", err)
	}

	return &apiResp, nil
}

// financialIndicatorResponse Python脚本返回的财务指标响应结构
type financialIndicatorResponse struct {
	Success           bool     `json:"success"`
	StockCode         string   `json:"stock_code"`
	Year              string   `json:"year"`
	Date              string   `json:"date"`
	RevenueGrowth     *float64 `json:"revenue_growth"`
	NetProfitGrowth   *float64 `json:"net_profit_growth"`
	GrossProfitMargin *float64 `json:"gross_profit_margin"`
	ROE               *float64 `json:"roe"`
	Error             string   `json:"error,omitempty"`
}

// FetchFinancialIndicators 调用Python脚本获取财务指标
// 优先获取上一年的数据，如果没有则尝试上上年的，都没有就返回nil
func FetchFinancialIndicators(ctx context.Context, stockCode string) (*model.KeyIndicators, error) {
	// 清理股票代码，只保留数字
	cleanCode := strings.TrimPrefix(stockCode, "SH")
	cleanCode = strings.TrimPrefix(cleanCode, "SZ")

	// 获取当前年份
	currentYear := time.Now().Year()

	// 尝试获取上一年和上上年的数据
	years := []int{currentYear - 1, currentYear - 2}

	for _, year := range years {
		// 获取项目根目录
		scriptPath := filepath.Join("scripts", "fetch_financial_indicators.py")

		// 执行Python脚本
		cmd := exec.CommandContext(ctx, "python3", scriptPath, cleanCode, fmt.Sprintf("%d", year))
		output, err := cmd.Output()
		if err != nil {
			// 如果命令执行失败，继续尝试下一年
			continue
		}

		// 解析JSON响应
		var resp financialIndicatorResponse
		if err := json.Unmarshal(output, &resp); err != nil {
			continue
		}

		// 如果成功获取数据，返回
		if resp.Success {
			indicators := &model.KeyIndicators{
				Year:              resp.Year,
				RevenueGrowth:     resp.RevenueGrowth,
				NetProfitGrowth:   resp.NetProfitGrowth,
				GrossProfitMargin: resp.GrossProfitMargin,
				ROE:               resp.ROE,
			}
			fmt.Printf("KeyIndicators - Year: %s, RevenueGrowth: %v, NetProfitGrowth: %v, GrossProfitMargin: %v, ROE: %v\n",
				indicators.Year,
				formatFloat(indicators.RevenueGrowth),
				formatFloat(indicators.NetProfitGrowth),
				formatFloat(indicators.GrossProfitMargin),
				formatFloat(indicators.ROE))
			return indicators, nil
		}
	}

	// 如果都没有获取到数据，返回nil（不返回错误，因为这是正常情况）
	return nil, nil
}
