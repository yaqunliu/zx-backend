package llm

import (
	"context"
	"testing"
)

func TestLLMClient(t *testing.T) {
	// 创建 LLM 客户端
	client, err := NewLLMClient()
	if err != nil {
		t.Skipf("Skipping test: %v", err)
		return
	}

	ctx := context.Background()

	// 测试生成公司基本面信息
	t.Run("GenerateCompanyInfo", func(t *testing.T) {
		companyData, err := client.GenerateCompanyInfo(ctx, "688158", "优刻得-W")
		if err != nil {
			t.Errorf("GenerateCompanyInfo failed: %v", err)
			return
		}

		if companyData == nil {
			t.Error("companyData is nil")
		}

		t.Logf("Company Overview: %+v", companyData.Overview)
	})

	// 测试生成行业基本面信息
	t.Run("GenerateIndustryInfo", func(t *testing.T) {
		// 先生成公司数据
		companyData, err := client.GenerateCompanyInfo(ctx, "600519", "贵州茅台")
		if err != nil {
			t.Skipf("Skip: cannot generate company data: %v", err)
			return
		}

		industryData, err := client.GenerateIndustryInfo(ctx, "600519", "贵州茅台", companyData)
		if err != nil {
			t.Errorf("GenerateIndustryInfo failed: %v", err)
			return
		}

		if industryData == nil {
			t.Error("industryData is nil")
		}

		t.Logf("MacroTrends count: %d", len(industryData.MacroTrends))
	})

	// 测试生成投资逻辑（需要先生成公司和行业数据）
	t.Run("GenerateInvestmentLogic", func(t *testing.T) {
		// 先生成公司和行业数据
		companyData, err := client.GenerateCompanyInfo(ctx, "600519", "贵州茅台")
		if err != nil {
			t.Skipf("Skip: cannot generate company data: %v", err)
			return
		}

		industryData, err := client.GenerateIndustryInfo(ctx, "600519", "贵州茅台", companyData)
		if err != nil {
			t.Skipf("Skip: cannot generate industry data: %v", err)
			return
		}

		// 生成投资逻辑
		investmentLogic, coreFeatures, err := client.GenerateInvestmentLogic(ctx, "600519", "贵州茅台", companyData, industryData)
		if err != nil {
			t.Errorf("GenerateInvestmentLogic failed: %v", err)
			return
		}

		if investmentLogic == nil {
			t.Error("investmentLogic is nil")
		}

		if len(coreFeatures) == 0 {
			t.Error("coreFeatures is empty")
		}

		t.Logf("Core features count: %d", len(coreFeatures))
	})
}
