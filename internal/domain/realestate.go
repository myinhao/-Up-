package domain

import (
	"financial-up-analyzer/internal/analyzer"
	"financial-up-analyzer/internal/model"
	"strings"
)

type RealEstateDomain struct {
	keywords []string
	entities []string
}

func NewRealEstateDomain() *RealEstateDomain {
	return &RealEstateDomain{
		keywords: []string{
			"房地产", "房价", "楼市", "商品房", "住宅", "商业地产",
			"开发商", "地产商", "物业公司", "物业管理",
			"土地", "土拍", "地价", "拿地", "土地储备",
			"限购", "限贷", "限售", "房地产政策", "调控",
			"租赁", "租房", "长租公寓", "保障性住房",
			"城市更新", "旧改", "棚改", "城中村",
		},
		entities: []string{
			"万科", "碧桂园", "保利发展", "中国恒大", "融创中国",
			"中海地产", "华润置地", "招商蛇口", "金地集团",
			"龙湖集团", "新城控股", "阳光城", "中南建设",
			"恒大物业", "碧桂园服务", "万科物业", "龙湖物业",
		},
	}
}

func (r *RealEstateDomain) Classify(text string) ([]model.Domain, float64) {
	var score float64
	textLower := strings.ToLower(text)

	for _, keyword := range r.keywords {
		if strings.Contains(textLower, strings.ToLower(keyword)) {
			score += 1.0
		}
	}

	for _, entity := range r.entities {
		if strings.Contains(textLower, strings.ToLower(entity)) {
			score += 2.0
		}
	}

	maxPossibleScore := float64(len(r.keywords) + len(r.entities)*2)
	normalizedScore := score / maxPossibleScore
	if normalizedScore > 1.0 {
		normalizedScore = 1.0
	}

	if score > 0 {
		return []model.Domain{model.DomainRealEstate}, normalizedScore
	}

	return []model.Domain{}, 0.0
}

func (r *RealEstateDomain) IsPrediction(text string) bool {
	return analyzer.IsPrediction(text)
}

func (r *RealEstateDomain) GetDomainType(text string) []model.DomainType {
	var types []model.DomainType
	textLower := strings.ToLower(text)

	estateTypes := map[string]model.DomainType{
		"住宅":   model.DomainTypeRealEstateResidential,
		"商品房": model.DomainTypeRealEstateResidential,
		"商业地产": model.DomainTypeRealEstateCommercial,
		"写字楼":  model.DomainTypeRealEstateCommercial,
		"商铺":   model.DomainTypeRealEstateCommercial,
	}

	for keyword, domainType := range estateTypes {
		if strings.Contains(textLower, strings.ToLower(keyword)) {
			types = append(types, domainType)
		}
	}

	return types
}
