package analyzer

import (
	"context"
	"financial-up-analyzer/internal/model"
	"regexp"
	"strings"
)

type PredictionAnalyzer struct {
	predictionPatterns []string
	directionPatterns  map[string]string
	timeHorizonPatterns map[string]string
}

func NewPredictionAnalyzer() *PredictionAnalyzer {
	return &PredictionAnalyzer{
		predictionPatterns: []string{
			`预计[^\n]{0,50}`,
			`预测[^\n]{0,50}`,
			`预期[^\n]{0,50}`,
			`未来[^\n]{0,50}`,
			`认为[^\n]{0,50}`,
			`看好[^\n]{0,50}`,
			`看空[^\n]{0,50}`,
			`机会在[^\n]{0,50}`,
			`风险在[^\n]{0,50}`,
			`布局[^\n]{0,50}`,
			`关注[^\n]{0,50}`,
		},
		directionPatterns: map[string]string{
			"多":  `(?:看多|买入|增持|看好|上涨|上升|多头|做多)`,
			"空":  `(?:看空|卖出|减持|看跌|下跌|下行|做空|空头)`,
			"中性": `(?:中性|观望|震荡|横盘)`,
		},
		timeHorizonPatterns: map[string]string{
			"短期":  `(?:短期|近期|近期内|1-3个月|本月|本季度)`,
			"中期":  `(?:中期|未来|1年内|1-2年|3年内)`,
			"长期":  `(?:长期|长期来看|未来5年|5年以上|长期看好)`,
		},
	}
}

func (p *PredictionAnalyzer) Analyze(ctx context.Context, content *model.Content) (*AnalysisResult, error) {
	predictions := p.extractPredictions(content.RawText)

	return &AnalysisResult{
		Sentiment: Sentiment{},
		Topics:    nil,
		Entities:  predictions,
	}, nil
}

func (p *PredictionAnalyzer) Name() string {
	return "PredictionAnalyzer"
}

func (p *PredictionAnalyzer) extractPredictions(text string) []Entity {
	var entities []Entity

	for _, pattern := range p.predictionPatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindAllString(text, -1)

		for _, match := range matches {
			direction := p.detectDirection(match)
			timeHorizon := p.detectTimeHorizon(match)

			entities = append(entities, Entity{
				Name:     match,
				Type:     "prediction",
				Position: 0,
			})

			if direction != "" {
				entities = append(entities, Entity{
					Name:     "direction:" + direction,
					Type:     "direction",
					Position: 0,
				})
			}

			if timeHorizon != "" {
				entities = append(entities, Entity{
					Name:     "time_horizon:" + timeHorizon,
					Type:     "time_horizon",
					Position: 0,
				})
			}
		}
	}

	return entities
}

func (p *PredictionAnalyzer) detectDirection(text string) string {
	for direction, pattern := range p.directionPatterns {
		re := regexp.MustCompile(pattern)
		if re.MatchString(text) {
			return direction
		}
	}
	return ""
}

func (p *PredictionAnalyzer) detectTimeHorizon(text string) string {
	for horizon, pattern := range p.timeHorizonPatterns {
		re := regexp.MustCompile(pattern)
		if re.MatchString(text) {
			return horizon
		}
	}
	return ""
}

func IsPrediction(text string) bool {
	predictionKeywords := []string{
		"预计", "预测", "预期", "未来", "认为", "看好", "看空",
		"机会", "风险", "布局", "关注", "建议", "推荐",
	}

	textLower := strings.ToLower(text)
	for _, keyword := range predictionKeywords {
		if strings.Contains(textLower, keyword) {
			return true
		}
	}
	return false
}
