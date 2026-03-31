package task

import (
	"encoding/json"
	"fmt"
	"zx-backend/internal/model"
)

// Stage 报告生成阶段
type Stage int

// 阶段常量（引用 model 包中的定义）
// 注意：所有业务类型的阶段都从 1 开始，通过业务类型（任务类型）区分
const (
	// 核心摘要报告阶段（1-3）
	StageGenerateCompanyInfo     Stage = model.StageGenerateCompanyInfo     // 生成公司信息
	StageGenerateIndustryInfo    Stage = model.StageGenerateIndustryInfo    // 生成行业信息
	StageGenerateInvestmentLogic Stage = model.StageGenerateInvestmentLogic // 生成投资逻辑

	// 深度研究报告阶段（1-5）
	StageDeepBasicInfo        Stage = model.StageDeepBasicInfo        // 收集基础信息
	StageDeepIndustryAnalysis Stage = model.StageDeepIndustryAnalysis // 生成行业分析
	StageDeepCompanyAnalysis  Stage = model.StageDeepCompanyAnalysis  // 生成公司分析
	StageDeepInvestmentAdvice Stage = model.StageDeepInvestmentAdvice // 生成投资建议
	StageDeepSummary          Stage = model.StageDeepSummary          // 生成摘要

	// 营销机会分析阶段（1-3）
	StageMarketingIdentifyPainPoints Stage = model.StageMarketingIdentifyPainPoints // 获取信息并识别痛点
	StageMarketingMatchPainPoints    Stage = model.StageMarketingMatchPainPoints    // 匹配痛点库
	StageMarketingGenerateReport     Stage = model.StageMarketingGenerateReport     // 生成营销报告
)

// String 返回阶段的字符串表示（通用描述）
// 由于所有业务类型的阶段都从1开始，只返回数字描述
func (s Stage) String() string {
	return fmt.Sprintf("Stage%d", s)
}

// MarshalJSON 实现 JSON 序列化
func (s Stage) MarshalJSON() ([]byte, error) {
	return json.Marshal(int(s))
}

// UnmarshalJSON 实现 JSON 反序列化
func (s *Stage) UnmarshalJSON(data []byte) error {
	var i int
	if err := json.Unmarshal(data, &i); err != nil {
		return err
	}
	*s = Stage(i)
	return nil
}

// IsValid 检查阶段是否有效
func (s Stage) IsValid() bool {
	// 所有阶段都在 1-5 范围内（深度研究报告最多5个阶段）
	return s >= 1 && s <= 5
}

// Int 返回阶段的整数值
func (s Stage) Int() int {
	return int(s)
}
