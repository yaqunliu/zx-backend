package llm

import (
	"testing"
)

func TestGetCompanyInfoPrompt(t *testing.T) {
	// 测试没有年报数据的情况
	promptWithoutReport := GetCompanyInfoPrompt(false)
	t.Log("=== Company Info Prompt (Without Annual Report) ===")
	t.Log(promptWithoutReport)
	t.Log("=== End of Company Info Prompt ===\n")

	// 测试有年报数据的情况
	promptWithReport := GetCompanyInfoPrompt(true)
	t.Log("=== Company Info Prompt (With Annual Report) ===")
	t.Log(promptWithReport)
	t.Log("=== End of Company Info Prompt ===\n")
}

func TestGetIndustryInfoPrompt(t *testing.T) {
	prompt := GetIndustryInfoPrompt()

	t.Log("=== Industry Info Prompt ===")
	t.Log(prompt)
	t.Log("=== End of Industry Info Prompt ===\n")
}

func TestGetInvestmentLogicPrompt(t *testing.T) {
	prompt := GetInvestmentLogicPrompt()

	t.Log("=== Investment Logic Prompt ===")
	t.Log(prompt)
	t.Log("=== End of Investment Logic Prompt ===\n")
}
