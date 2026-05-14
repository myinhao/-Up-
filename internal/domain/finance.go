package domain

import (
	"financial-up-analyzer/internal/analyzer"
	"financial-up-analyzer/internal/model"
	"strings"
)

type FinanceDomain struct {
	keywords []string
	entities []string
}

func NewFinanceDomain() *FinanceDomain {
	return &FinanceDomain{
		keywords: []string{
			"股票", "股市", "A股", "港股", "美股", "上证", "深证", "创业板", "科创板",
			"债券", "国债", "企业债", "可转债", "信用债",
			"基金", "公募基金", "私募基金", "ETF", "指数基金", "货币基金",
			"汇率", "美元", "欧元", "人民币", "日元", "英镑",
			"美联储", "加息", "降息", "央行", "货币政策",
			"通胀", "CPI", "PPI", "GDP", "经济数据",
			"券商", "银行", "保险", "信托", "期货", "期权",
		},
		entities: []string{
			"中金公司", "中信证券", "华泰证券", "国泰君安", "海通证券",
			"工商银行", "建设银行", "农业银行", "中国银行", "交通银行",
			"中国平安", "中国人寿", "太平洋保险",
			"高盛", "摩根士丹利", "摩根大通", "花旗",
			"美联储", "美国联邦储备",
		},
	}
}

func (f *FinanceDomain) Classify(text string) ([]model.Domain, float64) {
	var score float64
	textLower := strings.ToLower(text)

	for _, keyword := range f.keywords {
		if strings.Contains(textLower, strings.ToLower(keyword)) {
			score += 1.0
		}
	}

	for _, entity := range f.entities {
		if strings.Contains(textLower, strings.ToLower(entity)) {
			score += 2.0
		}
	}

	maxPossibleScore := float64(len(f.keywords) + len(f.entities)*2)
	normalizedScore := score / maxPossibleScore
	if normalizedScore > 1.0 {
		normalizedScore = 1.0
	}

	if score > 0 {
		return []model.Domain{model.DomainFinance}, normalizedScore
	}

	return []model.Domain{}, 0.0
}

func (f *FinanceDomain) IsPrediction(text string) bool {
	return analyzer.IsPrediction(text)
}

func (f *FinanceDomain) GetDomainType(text string) []model.DomainType {
	var types []model.DomainType
	textLower := strings.ToLower(text)

	financeTypes := map[string]model.DomainType{
		"股票":  model.DomainTypeFinanceStock,
		"股市":  model.DomainTypeFinanceStock,
		"债券":  model.DomainTypeFinanceBond,
		"基金":  model.DomainTypeFinanceFund,
		"汇率":  model.DomainTypeFinanceFX,
		"美元":  model.DomainTypeFinanceFX,
		"人民币": model.DomainTypeFinanceFX,
	}

	for keyword, domainType := range financeTypes {
		if strings.Contains(textLower, strings.ToLower(keyword)) {
			types = append(types, domainType)
		}
	}

	return types
}
