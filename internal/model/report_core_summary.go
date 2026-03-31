package model

import (
	"time"
)

// ========== 行业基本面相关结构 ==========

// MacroTrend 宏观环境和市场趋势
type MacroTrend struct {
	Title   string `json:"title"`   // 标题（<8个汉字）
	Content string `json:"content"` // 内容（<100个汉字）
}

// MarketScale 市场规模与结构
type MarketScale struct {
	Title   string `json:"title"`   // 标题（<8个汉字）
	Content string `json:"content"` // 内容（<100个汉字）
}

// IndustryChain 产业链结构
type IndustryChain struct {
	Upstream   string `json:"upstream"`   // 上游（<50个汉字）
	Midstream  string `json:"midstream"`  // 中游（<50个汉字）
	Downstream string `json:"downstream"` // 下游（<50个汉字）
}

// MarketShare 市场份额
type MarketShare struct {
	Title   string  `json:"title"`   // 公司名称
	Year    string  `json:"year"`    // 年份
	Percent float64 `json:"percent"` // 占比
}

// IndustryData 行业基本面数据
type IndustryData struct {
	MacroTrends   []MacroTrend  `json:"macro_trends"`   // 宏观环境和市场趋势（4条）
	MarketScale   []MarketScale `json:"market_scale"`   // 市场规模与结构（2条）
	IndustryChain IndustryChain `json:"industry_chain"` // 产业链结构
	MarketShare   []MarketShare `json:"market_share"`   // 市场份额（top3-5）
}

// ========== 公司基本面相关结构 ==========

// CompanyOverview 公司概况
type CompanyOverview struct {
	FoundedTime  string `json:"founded_time"`  // 成立时间
	ListedTime   string `json:"listed_time"`   // 上市时间
	MainProducts string `json:"main_products"` // 主要产品
}

// ProductStructure 产品结构
type ProductStructure struct {
	Title   string  `json:"title"`   // 产品名称
	Year    string  `json:"year"`    // 年份
	Percent float64 `json:"percent"` // 占比
}

// CoreCompetitiveness 核心竞争力
type CoreCompetitiveness struct {
	Title       string   `json:"title"`       // 标题（<8个汉字）
	Description []string `json:"description"` // 描述（3条，每条<20个汉字）
}

// FinancialPerformance 财务表现
type FinancialPerformance struct {
	Title       string   `json:"title"`       // 标题（<8个汉字）
	Year        string   `json:"year"`        // 年份
	Description []string `json:"description"` // 描述（3条，每条<20个汉字）
}

// FinancialIndicator 财务指标对比
type FinancialIndicator struct {
	Indicator    string `json:"indicator"`     // 指标名称
	Year         string `json:"year"`          // 年份
	CompanyValue string `json:"company_value"` // 公司数据
	IndustryAvg  string `json:"industry_avg"`  // 行业平均数据
	Evaluation   string `json:"evaluation"`    // 评价（优/良/差）
}

// KeyIndicators 关键财务指标
type KeyIndicators struct {
	Year              string   `json:"year"`                          // 年份
	RevenueGrowth     *float64 `json:"revenue_growth,omitempty"`      // 营收增长率（%）
	NetProfitGrowth   *float64 `json:"net_profit_growth,omitempty"`   // 净利润增长率（%）
	GrossProfitMargin *float64 `json:"gross_profit_margin,omitempty"` // 毛利率（%）
	ROE               *float64 `json:"roe,omitempty"`                 // 净资产收益率（%）
}

// CompanyData 公司基本面数据
type CompanyData struct {
	Overview             CompanyOverview        `json:"overview"`                 // 公司概况
	ProductStructure     []ProductStructure     `json:"product_structure"`        // 产品结构（top2-3）
	CoreCompetitiveness  []CoreCompetitiveness  `json:"core_competitiveness"`     // 核心竞争力（4条）
	FinancialPerformance []FinancialPerformance `json:"financial_performance"`    // 财务表现
	FinancialIndicators  []FinancialIndicator   `json:"financial_indicators"`     // 财务指标对比（4条）
	KeyIndicators        *KeyIndicators         `json:"key_indicators,omitempty"` // 关键财务指标
}

// ========== 投资逻辑相关结构 ==========

// InvestmentItem 投资逻辑条目
type InvestmentItem struct {
	Title   string `json:"title"`   // 标题（<8个汉字）
	Content string `json:"content"` // 内容（<100个汉字）
}

// InvestmentLogic 投资逻辑
type InvestmentLogic struct {
	ShortTerm   [3]InvestmentItem `json:"short_term"`   // 短期驱动（3条）
	MediumTerm  [3]InvestmentItem `json:"medium_term"`  // 中期成长（3条）
	LongTerm    [3]InvestmentItem `json:"long_term"`    // 长期价值（3条）
	RiskWarning [3]InvestmentItem `json:"risk_warning"` // 风险提示（3条）
}

// ========== 其他信息相关结构 ==========

// CoreFeature 核心特征
type CoreFeature struct {
	Title   string `json:"title"`   // 标题（<8个汉字）
	Content string `json:"content"` // 内容（<100个汉字）
}

// Executive 高管及实控人
type Executive struct {
	Name             string `json:"name"`               // 姓名
	Position         string `json:"position"`           // 职务
	PositionTypeCode string `json:"position_type_code"` // 职位类型代码
	Age              int    `json:"age"`                // 年龄
	Sex              string `json:"sex"`                // 性别
	HighDegree       string `json:"high_degree"`        // 学历
	Resume           string `json:"resume"`             // 简历
	Salary           *int   `json:"salary"`             // 薪酬（可能为null）
	HoldNum          *int64 `json:"hold_num"`           // 持股数（可能为null）
	IncumbentTime    string `json:"incumbent_time"`     // 任职时间
}

// OtherData 其他数据
type OtherData struct {
	CoreFeatures []CoreFeature `json:"core_features"` // 核心特征
	Executives   []Executive   `json:"executives"`    // 高管及实控人
}

// ========== 主表结构 ==========

// ReportCoreSummary 核心摘要报告详细数据
type ReportCoreSummary struct {
	ID              uint             `gorm:"primarykey" json:"id"`
	ReportID        string           `gorm:"type:varchar(36);not null;uniqueIndex:uk_report_id" json:"report_id"`
	StockCode       string           `gorm:"type:varchar(20);not null;index:idx_stock_code" json:"stock_code"`
	IndustryData    *IndustryData    `gorm:"type:json;serializer:json" json:"industry_data,omitempty"`    // 行业基本面数据
	CompanyData     *CompanyData     `gorm:"type:json;serializer:json" json:"company_data,omitempty"`     // 公司基本面数据
	InvestmentLogic *InvestmentLogic `gorm:"type:json;serializer:json" json:"investment_logic,omitempty"` // 投资逻辑数据
	OtherData       *OtherData       `gorm:"type:json;serializer:json" json:"other_data,omitempty"`       // 其他数据
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

func (ReportCoreSummary) TableName() string {
	return "zx_report_core_summary"
}
