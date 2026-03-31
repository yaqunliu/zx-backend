package model

import "time"

// ========== 公司画像 ==========
type CompanyProfile struct {
	StockCode      string        `json:"stock_code"`
	CompanyName    string        `json:"company_name"`
	GovernanceTags []string      `json:"governance_tags"` // 不超过5个
	CoreFeatures   []CoreFeature `json:"core_features"`   // 核心特征
	Executives     []Executive   `json:"executives"`      // 高管信息
}

// ========== 营销机会（公司层面）==========
type MarketingOpportunity struct {
	Title               string   `json:"title"`                // 标题
	Background          string   `json:"background"`           // 背景依据（≤300字）
	ReasonabilityLevel  string   `json:"reasonability_level"`  // 合理性等级：高/中/低
	ReasonabilityReason string   `json:"reasonability_reason"` // 合理性原因（≤100字）
	EntryLogic          string   `json:"entry_logic"`          // 切入逻辑（≤300字）
	MatchedServices     []string `json:"matched_services"`     // 可匹配服务方向
	PainPointIDs        []string `json:"pain_point_ids"`       // 关联痛点ID
}

// ========== 高管层面机会 ==========
type ExecutiveLevelOpportunity struct {
	Title               string   `json:"title"`                // 标题
	TargetPerson        string   `json:"target_person"`        // 目标对象（姓名+职位）
	Background          string   `json:"background"`           // 背景依据（≤300字）
	ReasonabilityLevel  string   `json:"reasonability_level"`  // 合理性等级：高/中/低
	ReasonabilityReason string   `json:"reasonability_reason"` // 合理性原因（≤100字）
	EntryLogic          string   `json:"entry_logic"`          // 切入逻辑（≤300字）
	MatchedServices     []string `json:"matched_services"`     // 可匹配服务方向
	PainPointIDs        []string `json:"pain_point_ids"`       // 关联痛点ID
}

// ========== 综合营销切入建议 ==========
// 优先切入方向
type PriorityDirection struct {
	Title         string `json:"title"`          // 标题
	ContactTarget string `json:"contact_target"` // 接触对象（例如：董秘办、证券部）
	EntryTopic    string `json:"entry_topic"`    // 切入话题
	Advantage     string `json:"advantage"`      // 优势
}

// 注意事项条目
type PrecautionItem struct {
	Title       string `json:"title"`       // 标题
	Description string `json:"description"` // 描述
}

// 综合营销切入建议
type MarketingSummary struct {
	PriorityDirection []PriorityDirection `json:"priority_direction"` // 优先切入方向
	StrategyAdvice    []string            `json:"strategy_advice"`    // 切入策略建议（3条）
	Precautions       []PrecautionItem    `json:"precautions"`        // 注意事项（3条）
}

// ========== GPT 输出结构 ==========
type MarketingOpportunityOutput struct {
	CompanyProfile              *CompanyProfile             `json:"company_profile"`
	CompanyLevelOpportunities   []MarketingOpportunity      `json:"company_level_opportunities"`
	ExecutiveLevelOpportunities []ExecutiveLevelOpportunity `json:"executive_level_opportunities"`
	Summary                     *MarketingSummary           `json:"summary"` // 综合营销切入建议
}

// ========== 主表 ==========
type MarketingOpportunityAnalysis struct {
	ID         uint   `gorm:"primarykey" json:"id"`
	AnalysisID string `gorm:"type:varchar(36);not null;uniqueIndex:uk_analysis_id" json:"analysis_id"`
	UserUUID   string `gorm:"type:varchar(36);not null;index:idx_user_uuid" json:"user_uuid"`
	StockCode  string `gorm:"type:varchar(20);not null;index:idx_stock_code" json:"stock_code"`
	StockName  string `gorm:"type:varchar(100);not null" json:"stock_name"`

	// 输入数据（审计用）- Stage 1
	ExecutivesRaw interface{} `gorm:"type:json;serializer:json" json:"executives_raw,omitempty"`

	// 中间步骤数据
	IdentifiedPainPoints *IdentifiedPainPoints    `gorm:"type:json;serializer:json" json:"identified_pain_points,omitempty"` // Stage 1 输出
	MatchedPainPoints    *PainPointMatchingResult `gorm:"type:json;serializer:json" json:"matched_pain_points,omitempty"`    // Stage 2 输出

	// GPT 输出结果 - Stage 3
	CompanyProfile              *CompanyProfile             `gorm:"type:json;serializer:json" json:"company_profile,omitempty"`
	CompanyLevelOpportunities   []MarketingOpportunity      `gorm:"type:json;serializer:json" json:"company_level_opportunities,omitempty"`
	ExecutiveLevelOpportunities []ExecutiveLevelOpportunity `gorm:"type:json;serializer:json" json:"executive_level_opportunities,omitempty"`
	Summary                     *MarketingSummary           `gorm:"type:json;serializer:json" json:"summary,omitempty"` // 综合营销切入建议

	// 元数据
	PainPointDBVersion string             `gorm:"type:varchar(50)" json:"pain_point_db_version,omitempty"`
	Status             HistoryRecordState `gorm:"type:varchar(20);not null;default:pending;index:idx_status" json:"status"`

	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func (MarketingOpportunityAnalysis) TableName() string {
	return "zx_marketing_opportunity_analysis"
}

// ========== 中间数据结构 ==========

// IdentifiedPainPoints 步骤1输出：识别的痛点
type IdentifiedPainPoints struct {
	CompanyPainPoints   []string `json:"company_pain_points"`   // 公司层面痛点
	ExecutivePainPoints []string `json:"executive_pain_points"` // 高管层面痛点
}

// MatchedPainPoint 步骤2输出：单个匹配的痛点
type MatchedPainPoint struct {
	PainPointID     string  `json:"pain_point_id"`    // 痛点ID
	ConfidenceScore float64 `json:"confidence_score"` // 置信度评分 0-1
	MatchingReason  string  `json:"matching_reason"`  // 匹配原因
}

// PainPointMatchingResult 步骤2输出：匹配的痛点列表
type PainPointMatchingResult struct {
	MatchedPainPoints []MatchedPainPoint `json:"matched_pain_points"` // Top 10
}
