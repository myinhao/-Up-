package analyzer

import (
	"testing"
)

func TestIsPrediction(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected bool
	}{
		{
			name:     "prediction keyword",
			text:     "预计这只股票会上涨",
			expected: true,
		},
		{
			name:     "multiple prediction keywords",
			text:     "预测未来半导体行业将迎来发展机遇",
			expected: true,
		},
		{
			name:     "no prediction keyword",
			text:     "今天天气很好，适合出去散步",
			expected: false,
		},
		{
			name:     "opportunity keyword",
			text:     "这是一个投资机会",
			expected: true,
		},
		{
			name:     "risk keyword",
			text:     "需要注意投资风险",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsPrediction(tt.text)
			if result != tt.expected {
				t.Errorf("IsPrediction(%s) = %v, want %v", tt.text, result, tt.expected)
			}
		})
	}
}

func TestPredictionAnalyzer_Name(t *testing.T) {
	analyzer := NewPredictionAnalyzer()
	if analyzer.Name() != "PredictionAnalyzer" {
		t.Errorf("Name() = %s, want PredictionAnalyzer", analyzer.Name())
	}
}
