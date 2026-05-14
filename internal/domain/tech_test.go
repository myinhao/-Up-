package domain

import (
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestTechDomain_Classify(t *testing.T) {
	domain := NewTechDomain()

	tests := []struct {
		name            string
		text            string
		expectedDomain  []model.Domain
		minScore        float64
	}{
		{
			name:           "semiconductor text",
			text:           "半导体行业国产替代加速，中芯国际发展迅速",
			expectedDomain: []model.Domain{model.DomainTech},
			minScore:       0.01,
		},
		{
			name:           "AI text",
			text:           "人工智能大模型发展迅速，OpenAI引领行业创新",
			expectedDomain: []model.Domain{model.DomainTech},
			minScore:       0.01,
		},
		{
			name:           "EV text",
			text:           "新能源汽车销量增长，比亚迪市场份额扩大",
			expectedDomain: []model.Domain{model.DomainTech},
			minScore:       0.01,
		},
		{
			name:           "no tech keywords",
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

func TestTechDomain_IsPrediction(t *testing.T) {
	domain := NewTechDomain()

	tests := []struct {
		name     string
		text     string
		expected bool
	}{
		{
			name:     "prediction text",
			text:     "预计AI行业未来会有大发展",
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

func TestTechDomain_GetDomainType(t *testing.T) {
	domain := NewTechDomain()

	tests := []struct {
		name          string
		text          string
		expectedTypes int
	}{
		{
			name:          "AI keywords",
			text:          "人工智能技术快速发展",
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
