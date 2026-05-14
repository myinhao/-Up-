package domain

import (
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestRealEstateDomain_Classify(t *testing.T) {
	domain := NewRealEstateDomain()

	tests := []struct {
		name            string
		text            string
		expectedDomain  []model.Domain
		minScore        float64
	}{
		{
			name:           "real estate text",
			text:           "房地产行业调控政策持续，房价走势平稳",
			expectedDomain: []model.Domain{model.DomainRealEstate},
			minScore:       0.01,
		},
		{
			name:           "developer text",
			text:           "万科销售业绩增长，拿地积极",
			expectedDomain: []model.Domain{model.DomainRealEstate},
			minScore:       0.01,
		},
		{
			name:           "no real estate keywords",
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

func TestRealEstateDomain_IsPrediction(t *testing.T) {
	domain := NewRealEstateDomain()

	tests := []struct {
		name     string
		text     string
		expected bool
	}{
		{
			name:     "prediction text",
			text:     "预计房价会上涨",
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

func TestRealEstateDomain_GetDomainType(t *testing.T) {
	domain := NewRealEstateDomain()

	tests := []struct {
		name          string
		text          string
		expectedTypes int
	}{
		{
			name:          "residential keywords",
			text:          "住宅市场成交活跃",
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
