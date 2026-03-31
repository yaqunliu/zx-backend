package task

import (
	"encoding/json"
	"testing"
)

func TestStage_String(t *testing.T) {
	tests := []struct {
		stage    Stage
		expected string
	}{
		{StageGenerateCompanyInfo, "GenerateCompanyInfo"},
		{StageGenerateIndustryInfo, "GenerateIndustryInfo"},
		{StageGenerateInvestmentLogic, "GenerateInvestmentLogic"},
		{Stage(99), "Unknown(99)"},
	}

	for _, tt := range tests {
		if got := tt.stage.String(); got != tt.expected {
			t.Errorf("Stage(%d).String() = %v, want %v", tt.stage, got, tt.expected)
		}
	}
}

func TestStage_IsValid(t *testing.T) {
	tests := []struct {
		stage    Stage
		expected bool
	}{
		{StageGenerateCompanyInfo, true},
		{StageGenerateIndustryInfo, true},
		{StageGenerateInvestmentLogic, true},
		{Stage(0), false},
		{Stage(4), false},
		{Stage(5), false},
		{Stage(99), false},
	}

	for _, tt := range tests {
		if got := tt.stage.IsValid(); got != tt.expected {
			t.Errorf("Stage(%d).IsValid() = %v, want %v", tt.stage, got, tt.expected)
		}
	}
}

func TestStage_JSON(t *testing.T) {
	tests := []struct {
		name  string
		stage Stage
	}{
		{"GenerateCompanyInfo", StageGenerateCompanyInfo},
		{"GenerateIndustryInfo", StageGenerateIndustryInfo},
		{"GenerateInvestmentLogic", StageGenerateInvestmentLogic},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test MarshalJSON
			data, err := json.Marshal(tt.stage)
			if err != nil {
				t.Fatalf("MarshalJSON error: %v", err)
			}

			// Test UnmarshalJSON
			var s Stage
			if err := json.Unmarshal(data, &s); err != nil {
				t.Fatalf("UnmarshalJSON error: %v", err)
			}

			if s != tt.stage {
				t.Errorf("After JSON round-trip, got %v, want %v", s, tt.stage)
			}
		})
	}
}

func TestStage_Int(t *testing.T) {
	tests := []struct {
		stage    Stage
		expected int
	}{
		{StageGenerateCompanyInfo, 1},
		{StageGenerateIndustryInfo, 2},
		{StageGenerateInvestmentLogic, 3},
	}

	for _, tt := range tests {
		if got := tt.stage.Int(); got != tt.expected {
			t.Errorf("Stage(%d).Int() = %v, want %v", tt.stage, got, tt.expected)
		}
	}
}
