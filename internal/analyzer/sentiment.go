package analyzer

import (
	"context"
	"financial-up-analyzer/internal/model"
	"strings"
)

type SentimentAnalyzer struct {
	positiveKeywords []string
	negativeKeywords []string
	neutralKeywords  []string
}

func NewSentimentAnalyzer() *SentimentAnalyzer {
	return &SentimentAnalyzer{
		positiveKeywords: []string{
			"看好", "推荐", "买入", "增持", "上涨", "上升", "增长",
			"突破", "新高", "强势", "机遇", "机会", "价值", "低估",
			"成长", "景气", "复苏", "反弹", "爆发", "领涨", "跑赢",
		},
		negativeKeywords: []string{
			"看空", "减持", "卖出", "下跌", "下降", "减少", "亏损",
			"风险", "危机", "衰退", "崩盘", "危险", "高估", "泡沫",
			"下行", "拖累", "跑输", "预警", "警示", "减持", "抛售",
		},
		neutralKeywords: []string{
			"观望", "中性", "等待", "震荡", "平稳", "横盘", "整理",
			"持平", "稳定", "波动", "调整", "分化", "轮动",
		},
	}
}

func (s *SentimentAnalyzer) Analyze(ctx context.Context, content *model.Content) (*AnalysisResult, error) {
	text := content.RawText

	positiveScore := s.calculateScore(text, s.positiveKeywords)
	negativeScore := s.calculateScore(text, s.negativeKeywords)
	neutralScore := s.calculateScore(text, s.neutralKeywords)

	total := positiveScore + negativeScore + neutralScore
	if total == 0 {
		total = 1
	}

	sentiment := Sentiment{
		Label:      "neutral",
		Score:      (positiveScore - negativeScore) / total,
		Confidence: float64(total) / float64(len(text)),
	}

	if positiveScore > negativeScore && positiveScore > neutralScore {
		sentiment.Label = "positive"
	} else if negativeScore > positiveScore && negativeScore > neutralScore {
		sentiment.Label = "negative"
	}

	return &AnalysisResult{
		Sentiment: sentiment,
		Topics:    nil,
		Entities:  nil,
	}, nil
}

func (s *SentimentAnalyzer) Name() string {
	return "SentimentAnalyzer"
}

func (s *SentimentAnalyzer) calculateScore(text string, keywords []string) float64 {
	var score float64
	textLower := strings.ToLower(text)

	for _, keyword := range keywords {
		count := strings.Count(textLower, strings.ToLower(keyword))
		score += float64(count)
	}

	return score
}
