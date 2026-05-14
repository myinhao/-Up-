package domain

import (
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestFinanceDomain_Classify(t *testing.T) {
	domain := NewFinanceDomain()

	tests := []struct {
		name            string
		text            string
		expectedDomain  []model.Domain
		minScore        float64
	}{
		{
			name:           "stock text",
			text:           "预计A股市场未来会上涨，建议关注券商板块",
			expectedDomain: []model.Domain{model.DomainFinance},
			minScore:       0.01,
		},
		{
			name:           "bond text",
			text:           "债券市场利率下行，国债配置价值凸显",
			expectedDomain: []model.Domain{model.DomainFinance},
			minScore:       0.01,
		},
		{
			name:           "FX text",
			text:           "人民币汇率波动加大，美元指数走强",
			expectedDomain: []model.Domain{model.DomainFinance},
			minScore:       0.01,
		},
		{
			name:           "no finance keywords",
			text:           "今天天气很好，适合出去散步",
			expectedDomain: []model.Domain{},
			minScore:       0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			domains, score := domain.Classify(tt.text)

			if len(domains) != len(tt.expectedDomain) {
				t.Errorf("Classify() returned %d domains, want %d", len(domains), len(tt.expectedDomain))
			}

			if len(domains) > 0 && domains[0] != tt.expectedDomain[0] {
				t.Errorf("Classify() domain = %s, want %s", domains[0], tt.expectedDomain[0])
			}

			if score < tt.minScore {
				t.Errorf("Classify() score = %f, want >= %f", score, tt.minScore)
			}
		})
	}
}

func TestFinanceDomain_IsPrediction(t *testing.T) {
	domain := NewFinanceDomain()

	tests := []struct {
		name     string
		text     string
		expected bool
	}{
		{
			name:     "prediction text",
			text:     "预计股市会上涨",
			expected: true,
		},
		{
			name:     "non-prediction text",
			text:     "今天天气很好",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := domain.IsPrediction(tt.text)
			if result != tt.expected {
				t.Errorf("IsPrediction(%s) = %v, want %v", tt.text, result, tt.expected)
			}
		})
	}
}

func TestFinanceDomain_GetDomainType(t *testing.T) {
	domain := NewFinanceDomain()

	tests := []struct {
		name          string
		text          string
		expectedTypes int
	}{
		{
			name:          "stock keywords",
			text:          "股票市场行情",
			expectedTypes: 1,
		},
		{
			name:          "no keywords",
			text:          "今天天气很好",
			expectedTypes: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			types := domain.GetDomainType(tt.text)
			if len(types) < tt.expectedTypes {
				t.Errorf("GetDomainType() returned %d types, want >= %d", len(types), tt.expectedTypes)
			}
		})
	}
}
