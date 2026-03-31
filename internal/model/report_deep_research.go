package model

import "time"

// ReportDeepResearch 深度研究报告详情
type ReportDeepResearch struct {
	ID               uint                  `gorm:"primarykey" json:"id"`
	ReportID         string                `gorm:"type:varchar(36);not null;uniqueIndex:uk_report_id" json:"report_id"` // 报告ID
	StockCode        string                `gorm:"type:varchar(20);not null;index:idx_stock_code" json:"stock_code"`    // 股票代码
	BasicInfo        *DeepBasicInfo        `gorm:"type:json;serializer:json" json:"basic_info,omitempty"`               // 基础信息（高管及实控人）
	IndustryAnalysis *DeepIndustryAnalysis `gorm:"type:json;serializer:json" json:"industry_analysis,omitempty"`        // 行业分析
	CompanyAnalysis  *DeepCompanyAnalysis  `gorm:"type:json;serializer:json" json:"company_analysis,omitempty"`         // 公司分析
	InvestmentAdvice *DeepInvestmentAdvice `gorm:"type:json;serializer:json" json:"investment_advice,omitempty"`        // 投资建议
	Summary          *DeepSummary          `gorm:"type:json;serializer:json" json:"summary,omitempty"`                  // 执行摘要
	CreatedAt        time.Time             `json:"created_at"`                                                          // 创建时间
	UpdatedAt        time.Time             `json:"updated_at"`                                                          // 更新时间
}

// TableName 指定表名
func (ReportDeepResearch) TableName() string {
	return "zx_report_deep_research"
}

// ========== Stage 1: 基础信息 ==========

// DeepBasicInfo 基础信息（Stage 1）
type DeepBasicInfo struct {
	StockName  string      `json:"stock_name"` // 股票名称
	Executives []Executive `json:"executives"` // 高管及实控人
}

// ========== Stage 2: 行业分析 ==========

// DeepIndustryAnalysis 行业分析（Stage 2）
type DeepIndustryAnalysis struct {
	MacroEnvironment     *MacroEnvironment     `json:"macro_environment"`     // 宏观环境
	MarketScale          *DeepMarketScale      `json:"market_scale"`          // 市场规模
	IndustryChain        *DeepIndustryChain    `json:"industry_chain"`        // 产业链全景图
	CompetitionLandscape *CompetitionLandscape `json:"competition_landscape"` // 竞争格局
}

// MacroEnvironment 宏观环境
type MacroEnvironment struct {
	GlobalMarketTrends *MacroItem `json:"global_market_trends"` // 全球市场趋势
	PolicyEnvironment  *MacroItem `json:"policy_environment"`   // 政策环境分析
}

// MacroItem 宏观条目
type MacroItem struct {
	Description string `json:"description"` // 描述
	Evidence    string `json:"evidence"`    // 带数字的佐证
}

// DeepMarketScale 市场规模
type DeepMarketScale struct {
	Global *MarketScaleData `json:"global"` // 全球市场规模
	China  *MarketScaleData `json:"china"`  // 中国市场规模
}

// MarketScaleData 市场规模数据
type MarketScaleData struct {
	PreviousYear          string `json:"previous_year"`           // 前一年年份
	PreviousYearData      string `json:"previous_year_data"`      // 前一年的数据
	CurrentYear           string `json:"current_year"`            // 今年年份
	CurrentYearPrediction string `json:"current_year_prediction"` // 今年的预测数据
	FutureYear            string `json:"future_year"`             // 未来n年具体年份
	FuturePrediction      string `json:"future_prediction"`       // 未来n年的预测数据
	AnnualGrowth          string `json:"annual_growth"`           // 年均增速
	DataSource            string `json:"data_source"`             // 数据来源
}

// DeepIndustryChain 产业链全景图
type DeepIndustryChain struct {
	Upstream   []string `json:"upstream"`   // 上游：4条说明，每条不超过7个字
	Midstream  []string `json:"midstream"`  // 中游：4条说明，每条不超过7个字
	Downstream []string `json:"downstream"` // 下游：4条说明，每条不超过7个字
}

// CompetitionLandscape 竞争格局
type CompetitionLandscape struct {
	InternationalGiants []CompetitorInfo  `json:"international_giants"` // 国际巨头（2个）
	DomesticPlayers     []CompetitorInfo  `json:"domestic_players"`     // 国内主要玩家（2-4个）
	CompetitionFocus    []CompetitionItem `json:"competition_focus"`    // 竞争焦点分析（3条）
}

// CompetitorInfo 竞争者信息
type CompetitorInfo struct {
	Name        string `json:"name"`        // 名称
	Description string `json:"description"` // 称为巨头的原因
	Tag         string `json:"tag"`         // 对描述的总结，不超过6个字
}

// CompetitionItem 竞争焦点条目
type CompetitionItem struct {
	Title       string `json:"title"`       // 标题
	Description string `json:"description"` // 描述
	Evidence    string `json:"evidence"`    // 用数字说明
}

// ========== Stage 3: 公司分析 ==========

// DeepCompanyAnalysis 公司分析（Stage 3）
type DeepCompanyAnalysis struct {
	CompanyOverview      *DeepCompanyOverview  `json:"company_overview"`      // 公司概况
	CoreCompetitiveness  []CoreCompetitiveItem `json:"core_competitiveness"`  // 核心竞争力，3条
	ProductComparison    []ProductCompareItem  `json:"product_comparison"`    // 产品对比条目，包含自己和2个左右主要竞争对手
	FinancialPerformance []FinancialPerfItem   `json:"financial_performance"` // 财务表现
	FinancialRisks       []FinancialRiskItem   `json:"financial_risks"`       // 财务风险，2条
	BusinessLayout       *BusinessLayout       `json:"business_layout"`       // 业务布局
	RiskAssessment       []RiskAssessmentItem  `json:"risk_assessment"`       // 风险评估，4条
	FutureOutlook        []FutureOutlookItem   `json:"future_outlook"`        // 未来展望，3条
	DevelopmentRoadmap   []RoadmapItem         `json:"development_roadmap"`   // 发展路线图
	AnnualReportTitle    string                `json:"annual_report_title"`   // 年报标题
	AnnualReportPDFUrl   string                `json:"annual_report_pdf_url"` // 年报PDF地址
}

// DeepCompanyOverview 公司概况
type DeepCompanyOverview struct {
	Introduction           string         `json:"introduction"`            // 公司简介，500字以内
	Milestones             []Milestone    `json:"milestones"`              // 重要里程碑
	FoundingTime           string         `json:"founding_time"`           // 成立时间
	ControllingShareholder string         `json:"controlling_shareholder"` // 控股股东
	ListingLocation        string         `json:"listing_location"`        // 上市地点
	LatestFinancing        string         `json:"latest_financing"`        // 最新融资
	CoreStrategies         []CoreStrategy `json:"core_strategies"`         // 核心战略，2条
}

// Milestone 里程碑
type Milestone struct {
	Year        string `json:"year"`        // 年份
	Description string `json:"description"` // 描述，50字以内
}

// CoreStrategy 核心战略
type CoreStrategy struct {
	Title       string `json:"title"`       // 标题
	Description string `json:"description"` // 描述，100字
	Tag         string `json:"tag"`         // 标签，6字以内
}

// CoreCompetitiveItem 核心竞争力条目
type CoreCompetitiveItem struct {
	Title    string   `json:"title"`    // 标题，8字以内
	Evidence []string `json:"evidence"` // 佐证，4条，每条12字以内
}

// ProductCompareItem 产品对比条目
type ProductCompareItem struct {
	Product       string `json:"product"`        // 产品
	Brand         string `json:"brand"`          // 品牌
	Price         string `json:"price"`          // 终端价格
	MainScenarios string `json:"main_scenarios"` // 主要场景
	ProductScore  int    `json:"product_score"`  // 产品力得分，1-5
	BrandScore    int    `json:"brand_score"`    // 品牌力得分，1-5
}

// FinancialPerfItem 财务表现条目
type FinancialPerfItem struct {
	Title                string              `json:"title"`                 // 标题
	Year                 string              `json:"year"`                  // 年份
	FinancialNumber      string              `json:"financial_number"`      // 数值
	FinancialIndicator   string              `json:"financial_indicator"`   // 财务指标，例如：毛利率、现金流、营收
	FinancialDescription string              `json:"financial_description"` // 数值描述
	Evidence             []FinancialEvidence `json:"evidence"`              // 3条，能够佐证说明财务数字的指标
}

// FinancialEvidence 财务佐证
type FinancialEvidence struct {
	Name       string `json:"name"`       // 指标名称
	Number     string `json:"number"`     // 指标数值
	Comparison string `json:"comparison"` // 例如：上一周期环比
}

// FinancialRiskItem 财务风险条目
type FinancialRiskItem struct {
	Title       string `json:"title"`       // 标题
	Description string `json:"description"` // 描述，最好带有数字
}

// BusinessLayout 业务布局
type BusinessLayout struct {
	MainBusinesses   []MainBusiness    `json:"main_businesses"`   // 主营业务，3条
	CooperationCases []CooperationCase `json:"cooperation_cases"` // 合作案例
}

// MainBusiness 主营业务
type MainBusiness struct {
	Name        string   `json:"name"`        // 名称
	Year        string   `json:"year"`        // 年份
	Description string   `json:"description"` // 描述，小于50字
	Number      string   `json:"number"`      // 数值
	Evidence    []string `json:"evidence"`    // 佐证，4条，每条小于20字
}

// CooperationCase 合作案例
type CooperationCase struct {
	Partner     string `json:"partner"`     // 合作商名称
	Description string `json:"description"` // 描述
	Evaluation  string `json:"evaluation"`  // 合作商评价
}

// RiskAssessmentItem 风险评估条目
type RiskAssessmentItem struct {
	Level    string   `json:"level"`    // 等级，高、中、低
	Title    string   `json:"title"`    // 标题
	Evidence []string `json:"evidence"` // 佐证，3条，小于20字
}

// FutureOutlookItem 未来展望条目
type FutureOutlookItem struct {
	Title    string   `json:"title"`    // 标题
	Evidence []string `json:"evidence"` // 佐证，3-4条，每条不超过100字
}

// RoadmapItem 发展路线图条目
type RoadmapItem struct {
	Year        string `json:"year"`        // 年份
	Title       string `json:"title"`       // 标题
	Description string `json:"description"` // 描述
}

// ========== Stage 4: 投资建议 ==========

// DeepInvestmentAdvice 投资建议（Stage 4）
type DeepInvestmentAdvice struct {
	FinalConclusion                 string                   `json:"final_conclusion"`                  // 最终结论
	IndustryInvestmentOpportunities []string                 `json:"industry_investment_opportunities"` // 行业投资机会总结，4条
	CompanyValueAssessment          []string                 `json:"company_value_assessment"`          // 公司价值评估，4条
	FundInvestmentAdvice            *FundInvestmentAdvice    `json:"fund_investment_advice"`            // 大型公募基金投资建议
	CompanyControllerAdvice         *CompanyControllerAdvice `json:"company_controller_advice"`         // 上市公司实控人投资建议
}

// FundInvestmentAdvice 大型公募基金投资建议
type FundInvestmentAdvice struct {
	ShortTerm string `json:"short_term"` // 长期策略
	LongTerm  string `json:"long_term"`  // 短期策略
}

// CompanyControllerAdvice 上市公司实控人投资建议
type CompanyControllerAdvice struct {
	IndustryInsights       string `json:"industry_insights"`       // 行业启示
	CooperationCompetition string `json:"cooperation_competition"` // 合作与竞争
}

// ========== Stage 5: 摘要 ==========

// DeepSummary 报告摘要（Stage 5）
type DeepSummary struct {
	FinalConclusion         string        `json:"final_conclusion"`         // 最终结论，不超过100字
	CoreConclusion          string        `json:"core_conclusion"`          // 核心结论，不超过150字
	InvestmentOpportunities []string      `json:"investment_opportunities"` // 投资机遇，4条，每条不超过100字
	RiskChallenges          []string      `json:"risk_challenges"`          // 风险挑战，4条，每条不超过100字
	CoreFeatures            []CoreFeature `json:"core_features"`            // 核心特征，4条
}
