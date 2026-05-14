package domain

import (
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestEnergyDomain_Classify(t *testing.T) {
	domain := NewEnergyDomain()

	tests := []struct {
		name            string
		text            string
		expectedDomain  []model.Domain
		minScore        float64
	}{
		{
			name:           "solar energy text",
			text:           "光伏行业迎来爆发期，隆基绿能业绩增长强劲",
			expectedDomain: []model.Domain{model.DomainEnergy},
			minScore:       0.01,
		},
		{
			name:           "wind energy text",
			text:           "风电行业发展迅速，金风科技海上风电项目进展顺利",
			expectedDomain: []model.Domain{model.DomainEnergy},
			minScore:       0.01,
		},
		{
			name:           "storage text",
			text:           "储能市场前景广阔，宁德时代产能扩张",
			expectedDomain: []model.Domain{model.DomainEnergy},
			minScore:       0.01,
		},
		{
			name:           "no energy keywords",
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

func TestEnergyDomain_IsPrediction(t *testing.T) {
	domain := NewEnergyDomain()

	tests := []struct {
		name     string
		text     string
		expected bool
	}{
		{
			name:     "prediction text",
			text:     "预计光伏行业未来会迎来大发展",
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

func TestEnergyDomain_GetDomainType(t *testing.T) {
	domain := NewEnergyDomain()

	tests := []struct {
		name          string
		text          string
		expectedTypes int
	}{
		{
			name:          "solar keywords",
			text:          "光伏组件价格上涨",
			expectedTypes: 1,
		},
		{
			name:          "multiple keywords",
			text:          "光伏和风电都有投资机会",
			expectedTypes: 2,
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
