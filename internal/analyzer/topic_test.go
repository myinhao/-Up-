package analyzer

import (
	"context"
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestTopicAnalyzer_Analyze(t *testing.T) {
	analyzer := NewTopicAnalyzer()

	tests := []struct {
		name         string
		text         string
		expectedTopic string
	}{
		{
			name:         "solar energy topic",
			text:         "光伏行业迎来爆发期，隆基绿能业绩增长强劲",
			expectedTopic: "光伏",
		},
		{
			name:         "EV topic",
			text:         "新能源汽车销量持续增长，宁德时代领先全球",
			expectedTopic: "新能源汽车",
		},
		{
			name:         "semiconductor topic",
			text:         "半导体行业国产替代加速，中芯国际发展迅速",
			expectedTopic: "半导体",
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

			found := false
			for _, topic := range result.Topics {
				if topic.Name == tt.expectedTopic {
					found = true
					if topic.Confidence <= 0 {
						t.Errorf("Topic confidence should be > 0")
					}
					break
				}
			}

			if !found {
				t.Errorf("Topic %s not found in results", tt.expectedTopic)
			}
		})
	}
}

func TestTopicAnalyzer_Name(t *testing.T) {
	analyzer := NewTopicAnalyzer()
	if analyzer.Name() != "TopicAnalyzer" {
		t.Errorf("Name() = %s, want TopicAnalyzer", analyzer.Name())
	}
}

func TestTopicAnalyzer_CalculateTopicScore(t *testing.T) {
	analyzer := NewTopicAnalyzer()

	tests := []struct {
		name     string
		text     string
		patterns []string
		minScore float64
	}{
		{
			name:     "high score",
			text:     "光伏太阳能组件硅片电池片",
			patterns: analyzer.topicPatterns["光伏"],
			minScore: 0.1,
		},
		{
			name:     "low score",
			text:     "今天天气很好",
			patterns: analyzer.topicPatterns["光伏"],
			minScore: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := analyzer.calculateTopicScore(tt.text, tt.patterns)
			if score < tt.minScore {
				t.Errorf("calculateTopicScore() = %f, want >= %f", score, tt.minScore)
			}
		})
	}
}

func TestTopicAnalyzer_ExtractEntities(t *testing.T) {
	analyzer := NewTopicAnalyzer()

	text := "比亚迪股票上涨，宁德时代业绩增长，预计达到100亿营收"

	entities := analyzer.extractEntities(text)

	if len(entities) == 0 {
		t.Error("Should extract at least some entities")
	}

	t.Logf("Extracted %d entities", len(entities))
}
