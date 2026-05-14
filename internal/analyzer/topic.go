package analyzer

import (
	"context"
	"financial-up-analyzer/internal/model"
	"regexp"
	"strings"
)

type TopicAnalyzer struct {
	topicPatterns map[string][]string
}

func NewTopicAnalyzer() *TopicAnalyzer {
	return &TopicAnalyzer{
		topicPatterns: map[string][]string{
			"光伏":     {"光伏", "太阳能", "组件", "硅片", "电池片", "隆基", "通威", "天合光能"},
			"风电":     {"风电", "风机", "风能", "叶片", "金风科技", "明阳智能"},
			"储能":     {"储能", "锂电池", "储能电池", "PACK", "PCS", "温控"},
			"新能源汽车": {"新能源", "电动车", "电动汽车", "锂电", "电池", "宁德时代", "比亚迪", "特斯拉"},
			"半导体":    {"半导体", "芯片", "集成电路", "晶圆", "封装", "测试", "中芯国际"},
			"AI":      {"人工智能", "AI", "大模型", "机器学习", "深度学习", "NLP"},
			"房地产":    {"房地产", "房价", "地产", "万科", "碧桂园", "保利", "商品房"},
			"金融":     {"金融", "银行", "券商", "保险", "证券", "基金"},
			"宏观经济":   {"GDP", "CPI", "PPI", "美联储", "加息", "降息", "通胀", "央行"},
			"消费":     {"消费", "零售", "电商", "白酒", "食品", "家电", "旅游"},
		},
	}
}

func (t *TopicAnalyzer) Analyze(ctx context.Context, content *model.Content) (*AnalysisResult, error) {
	text := content.RawText
	var topics []Topic

	for topicName, patterns := range t.topicPatterns {
		score := t.calculateTopicScore(text, patterns)
		if score > 0 {
			topics = append(topics, Topic{
				Name:       topicName,
				Confidence: score,
			})
		}
	}

	return &AnalysisResult{
		Sentiment: Sentiment{},
		Topics:    topics,
		Entities:  t.extractEntities(text),
	}, nil
}

func (t *TopicAnalyzer) Name() string {
	return "TopicAnalyzer"
}

func (t *TopicAnalyzer) calculateTopicScore(text string, patterns []string) float64 {
	var score float64
	textLower := strings.ToLower(text)

	for _, pattern := range patterns {
		count := strings.Count(textLower, strings.ToLower(pattern))
		score += float64(count)
	}

	maxScore := float64(len(patterns) * 3)
	if maxScore == 0 {
		return 0
	}

	normalizedScore := score / maxScore
	if normalizedScore > 1 {
		normalizedScore = 1
	}

	return normalizedScore
}

func (t *TopicAnalyzer) extractEntities(text string) []Entity {
	var entities []Entity

	entityPatterns := map[string]string{
		"stock":  `(?:[\p{Han}]{2,6}(?:股份|集团|科技|能源|银行|证券)?)`,
		"money":  `(?:\d+(?:\.\d+)?(?:亿|万|千)?(?:元|美元|人民币))`,
		"percent": `(?:\d+(?:\.\d+)?%)`,
	}

	for entityType, pattern := range entityPatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindAllStringSubmatch(text, -1)

		for i, match := range matches {
			if len(match) > 0 {
				entities = append(entities, Entity{
					Name:     match[0],
					Type:     entityType,
					Position: i,
				})
			}
		}
	}

	return entities
}
