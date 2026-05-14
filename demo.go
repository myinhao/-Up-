package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

type SourceType string

const (
	SourceTypeAudio SourceType = "audio"
	SourceTypeVideo SourceType = "video"
	SourceTypeText  SourceType = "text"
	SourceTypeImage SourceType = "image"
)

type Domain string

const (
	DomainEnergy     Domain = "能源"
	DomainTech       Domain = "科技"
	DomainFinance    Domain = "金融"
	DomainRealEstate Domain = "房地产"
)

type Direction string

const (
	DirectionLong    Direction = "多"
	DirectionShort   Direction = "空"
	DirectionNeutral Direction = "中性"
)

type Content struct {
	ID         string
	SourceType SourceType
	Up主ID     string
	Platform   string
	RawText    string
	Timestamp  time.Time
	Metadata   map[string]interface{}
}

type Prediction struct {
	ID             string
	Up主ID         string
	ContentID      string
	Domain         Domain
	PredictionText string
	Target         string
	Direction      Direction
	Confidence     float64
	CreatedAt      time.Time
}

func generateID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func main() {
	testText := `预计光伏行业未来会迎来大发展，隆基绿能和通威股份业绩有望持续增长。同时，风电和储能也有很好的投资机会。

AI和半导体行业也值得关注，中芯国际和英伟达可能会有不错的表现。

股市整体看好，建议关注券商板块，预计A股会上涨。`

	fmt.Println("========================================")
	fmt.Println("     财经UP主分析系统")
	fmt.Println("========================================")
	fmt.Printf("处理类型: text\n")
	fmt.Printf("输入内容: \n%s\n", testText)
	fmt.Println()

	content := &Content{
		ID:         generateID(),
		SourceType: SourceTypeText,
		RawText:    testText,
		Timestamp:  time.Now(),
		Metadata:   make(map[string]interface{}),
	}

	fmt.Printf("✅ 内容提取成功\n")
	fmt.Printf("   ID: %s\n", content.ID)
	fmt.Printf("   文本长度: %d\n", len(content.RawText))
	fmt.Println()

	predictions := analyzePredictions(content)

	fmt.Printf("✅ 分析完成，发现 %d 条预测\n", len(predictions))
	fmt.Println()

	if len(predictions) > 0 {
		fmt.Println("📊 发现的预测：")
		for i, pred := range predictions {
			fmt.Printf("  %d. 【%s】 %s\n", i+1, pred.Domain, pred.PredictionText)
			fmt.Printf("     方向: %s, 置信度: %.0f%%\n", pred.Direction, pred.Confidence*100)
			fmt.Println()
		}
	} else {
		fmt.Println("ℹ️ 未发现明显的预测内容")
	}

	fmt.Println("========================================")
	fmt.Println("     处理完成！")
	fmt.Println("========================================")
}

func analyzePredictions(content *Content) []*Prediction {
	var predictions []*Prediction

	text := content.RawText

	domainKeywords := map[Domain][]string{
		DomainEnergy:     {"光伏", "太阳能", "风电", "储能", "锂电池", "核电", "火电", "水电", "电网", "新能源", "绿色能源"},
		DomainTech:       {"半导体", "芯片", "AI", "人工智能", "大模型", "新能源车", "消费电子", "软件", "云计算"},
		DomainFinance:    {"股票", "股市", "A股", "债券", "基金", "汇率", "降息", "加息", "通胀", "GDP"},
		DomainRealEstate: {"房地产", "房价", "楼市", "住宅", "商业地产", "开发商", "万科", "保利", "碧桂园"},
	}

	directionPatterns := map[Direction][]string{
		DirectionLong:  {"看好", "上涨", "增长", "爆发", "买入", "推荐", "机会", "低估", "发展", "突破", "新高"},
		DirectionShort: {"看空", "下跌", "风险", "卖出", "减持", "高估", "衰退", "危机", "泡沫"},
	}

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		for domain, keywords := range domainKeywords {
			found := false
			for _, keyword := range keywords {
				if strings.Contains(line, keyword) {
					found = true
					break
				}
			}

			if found {
				direction := DirectionNeutral
				for dir, dirKeywords := range directionPatterns {
					for _, dirKeyword := range dirKeywords {
						if strings.Contains(line, dirKeyword) {
							direction = dir
							break
						}
					}
				}

				prediction := &Prediction{
					ID:             generateID(),
					ContentID:      content.ID,
					Domain:         domain,
					PredictionText: line,
					Direction:      direction,
					Confidence:     0.8,
					CreatedAt:      time.Now(),
				}

				predictions = append(predictions, prediction)
				break
			}
		}
	}

	return predictions
}
