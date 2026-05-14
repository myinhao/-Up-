package analyzer

import (
	"context"
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestSentimentAnalyzer_Analyze(t *testing.T) {
	analyzer := NewSentimentAnalyzer()

	tests := []struct {
		name     string
		text     string
		expected string
	}{
		{
			name:     "positive text",
			text:     "非常看好这只股票，预计未来会上涨，推荐买入",
			expected: "positive",
		},
		{
			name:     "negative text",
			text:     "看空这只股票，风险很大，预计会下跌，建议卖出",
			expected: "negative",
		},
		{
			name:     "neutral text",
			text:     "目前市场观望情绪浓厚，预计会震荡整理",
			expected: "neutral",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := &model.Content{
				ID:      "test-123",
				RawText: tt.text,
			}

			result, err := analyzer.Analyze(context.Background(), content)
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}

			if result.Sentiment.Label != tt.expected {
				t.Errorf("Sentiment = %s, want %s", result.Sentiment.Label, tt.expected)
			}
		})
	}
}

func TestSentimentAnalyzer_Name(t *testing.T) {
	analyzer := NewSentimentAnalyzer()
	if analyzer.Name() != "SentimentAnalyzer" {
		t.Errorf("Name() = %s, want SentimentAnalyzer", analyzer.Name())
	}
}

func TestSentimentAnalyzer_CalculateScore(t *testing.T) {
	analyzer := NewSentimentAnalyzer()

	tests := []struct {
		name     string
		text     string
		keywords []string
		minScore float64
	}{
		{
			name:     "positive keywords",
			text:     "看好上涨推荐买入",
			keywords: analyzer.positiveKeywords,
			minScore: 1,
		},
		{
			name:     "no match",
			text:     "今天天气很好",
			keywords: analyzer.positiveKeywords,
			minScore: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := analyzer.calculateScore(tt.text, tt.keywords)
			if score < tt.minScore {
				t.Errorf("calculateScore() = %f, want >= %f", score, tt.minScore)
			}
		})
	}
}
