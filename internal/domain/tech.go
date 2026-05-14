package domain

import (
	"financial-up-analyzer/internal/analyzer"
	"financial-up-analyzer/internal/model"
	"strings"
)

type TechDomain struct {
	keywords []string
	entities []string
}

func NewTechDomain() *TechDomain {
	return &TechDomain{
		keywords: []string{
			"半导体", "芯片", "集成电路", "晶圆", "封装", "测试", "IDM", "Fabless",
			"AI", "人工智能", "大模型", "机器学习", "深度学习", "NLP", "计算机视觉",
			"新能源汽车", "电动车", "电动汽车", "智能驾驶", "自动驾驶", "车联网",
			"消费电子", "手机", "电脑", "平板", "可穿戴设备", "智能家居",
			"软件", "SaaS", "云计算", "大数据", "物联网", "5G", "6G",
			"元宇宙", "VR", "AR", "MR",
		},
		entities: []string{
			"中芯国际", "华虹半导体", "长江存储", "合肥长鑫",
			"英伟达", "AMD", "英特尔", "高通", "联发科",
			"OpenAI", "谷歌", "微软", "Meta", "百度", "阿里云",
			"特斯拉", "蔚来", "理想", "小鹏", "比亚迪",
			"苹果", "华为", "小米", "OPPO", "vivo",
			"腾讯", "阿里", "字节跳动", "美团",
		},
	}
}

func (t *TechDomain) Classify(text string) ([]model.Domain, float64) {
	var score float64
	textLower := strings.ToLower(text)

	for _, keyword := range t.keywords {
		if strings.Contains(textLower, strings.ToLower(keyword)) {
			score += 1.0
		}
	}

	for _, entity := range t.entities {
		if strings.Contains(textLower, strings.ToLower(entity)) {
			score += 2.0
		}
	}

	maxPossibleScore := float64(len(t.keywords) + len(t.entities)*2)
	normalizedScore := score / maxPossibleScore
	if normalizedScore > 1.0 {
		normalizedScore = 1.0
	}

	if score > 0 {
		return []model.Domain{model.DomainTech}, normalizedScore
	}

	return []model.Domain{}, 0.0
}

func (t *TechDomain) IsPrediction(text string) bool {
	return analyzer.IsPrediction(text)
}

func (t *TechDomain) GetDomainType(text string) []model.DomainType {
	var types []model.DomainType
	textLower := strings.ToLower(text)

	techTypes := map[string]model.DomainType{
		"半导体": model.DomainTypeTechSemiconductor,
		"芯片":   model.DomainTypeTechSemiconductor,
		"AI":    model.DomainTypeTechAI,
		"人工智能": model.DomainTypeTechAI,
		"新能源汽车": model.DomainTypeTechEV,
		"电动车":  model.DomainTypeTechEV,
		"消费电子": model.DomainTypeTechConsumer,
		"手机":   model.DomainTypeTechConsumer,
	}

	for keyword, domainType := range techTypes {
		if strings.Contains(textLower, strings.ToLower(keyword)) {
			types = append(types, domainType)
		}
	}

	return types
}
