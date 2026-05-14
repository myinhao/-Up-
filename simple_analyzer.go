package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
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
	sourceType := flag.String("type", "text", "Source type: audio, video, text, image")
	inputPath := flag.String("input", "", "Input file path")
	flag.Parse()

	if *inputPath == "" {
		fmt.Println("Input path is required")
		fmt.Println("\nUsage: analyzer -type=text -input=test_input.txt")
		flag.PrintDefaults()
		os.Exit(1)
	}

	fmt.Println("========================================")
	fmt.Println("     财经UP主分析系统")
	fmt.Println("========================================")
	fmt.Printf("处理类型: %s\n", *sourceType)
	fmt.Printf("输入文件: %s\n", *inputPath)
	fmt.Println()

	var content *Content
	var err error

	switch *sourceType {
	case "text":
		content, err = processText(*inputPath)
	case "audio":
		content, err = processAudio(*inputPath)
	case "video":
		content, err = processVideo(*inputPath)
	case "image":
		content, err = processImage(*inputPath)
	default:
		fmt.Printf("未知类型: %s\n", *sourceType)
		os.Exit(1)
	}

	if err != nil {
		fmt.Printf("处理失败: %v\n", err)
		os.Exit(1)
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

func processText(path string) (*Content, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var text strings.Builder
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text.WriteString(scanner.Text())
		text.WriteString("\n")
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return &Content{
		ID:         generateID(),
		SourceType: SourceTypeText,
		RawText:    strings.TrimSpace(text.String()),
		Timestamp:  time.Now(),
		Metadata:   make(map[string]interface{}),
	}, nil
}

func processAudio(path string) (*Content, error) {
	return &Content{
		ID:         generateID(),
		SourceType: SourceTypeAudio,
		RawText:    "音频内容需要ASR服务处理",
		Timestamp:  time.Now(),
		Metadata:   map[string]interface{}{"file": path},
	}, nil
}

func processVideo(path string) (*Content, error) {
	return &Content{
		ID:         generateID(),
		SourceType: SourceTypeVideo,
		RawText:    "视频内容需要OCR+ASR服务处理",
		Timestamp:  time.Now(),
		Metadata:   map[string]interface{}{"file": path},
	}, nil
}

func processImage(path string) (*Content, error) {
	return &Content{
		ID:         generateID(),
		SourceType: SourceTypeImage,
		RawText:    "图片内容需要OCR服务处理",
		Timestamp:  time.Now(),
		Metadata:   map[string]interface{}{"file": path},
	}, nil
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
			for _, keyword := range keywords {
				if strings.Contains(line, keyword) {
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
	}

	return predictions
}
