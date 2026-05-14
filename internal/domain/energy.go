package domain

import (
	"financial-up-analyzer/internal/analyzer"
	"financial-up-analyzer/internal/model"
	"strings"
)

type EnergyDomain struct {
	keywords    []string
	entities    []string
}

func NewEnergyDomain() *EnergyDomain {
	return &EnergyDomain{
		keywords: []string{
			"光伏", "太阳能", "组件", "硅片", "电池片", "光伏逆变器", "光伏支架",
			"风电", "风机", "风能", "叶片", "风电机组", "海上风电", "陆上风电",
			"储能", "锂电池", "储能电池", "PACK", "PCS", "温控", "储能系统", "电化学储能",
			"核电", "核能", "核电站", "核电设备",
			"火电", "火力发电", "燃煤发电", "燃气发电",
			"水电", "水力发电", "水电站",
			"电网", "输配电", "特高压", "智能电网", "配电",
			"新能源", "绿电", "清洁能源", "可再生能源",
			"电力", "电价", "电力市场", "电力改革",
		},
		entities: []string{
			"隆基绿能", "通威股份", "天合光能", "晶澳科技", "晶科能源", "东方日升",
			"金风科技", "明阳智能", "远景能源", "运达风电", "三一重能",
			"宁德时代", "比亚迪", "亿纬锂能", "国轩高科", "欣旺达",
			"阳光电源", "固德威", "锦浪科技", "上能电气",
			"中国核电", "中广核", "华能", "华电", "大唐", "国电投",
			"长江电力", "华能水电", "国投电力",
			"国家电网", "南方电网", "许继电气", "平高电气",
		},
	}
}

func (e *EnergyDomain) Classify(text string) ([]model.Domain, float64) {
	var score float64
	textLower := strings.ToLower(text)

	for _, keyword := range e.keywords {
		if strings.Contains(textLower, strings.ToLower(keyword)) {
			score += 1.0
		}
	}

	for _, entity := range e.entities {
		if strings.Contains(textLower, strings.ToLower(entity)) {
			score += 2.0
		}
	}

	maxPossibleScore := float64(len(e.keywords) + len(e.entities)*2)
	normalizedScore := score / maxPossibleScore
	if normalizedScore > 1.0 {
		normalizedScore = 1.0
	}

	if score > 0 {
		return []model.Domain{model.DomainEnergy}, normalizedScore
	}

	return []model.Domain{}, 0.0
}

func (e *EnergyDomain) IsPrediction(text string) bool {
	return analyzer.IsPrediction(text)
}

func (e *EnergyDomain) GetDomainType(text string) []model.DomainType {
	var types []model.DomainType
	textLower := strings.ToLower(text)

	energyTypes := map[string]model.DomainType{
		"光伏": model.DomainTypeEnergySolar,
		"太阳能": model.DomainTypeEnergySolar,
		"风电": model.DomainTypeEnergyWind,
		"风机": model.DomainTypeEnergyWind,
		"储能": model.DomainTypeEnergyStorage,
		"锂电池": model.DomainTypeEnergyStorage,
		"核电": model.DomainTypeEnergyNuclear,
		"核能": model.DomainTypeEnergyNuclear,
		"火电": model.DomainTypeEnergyThermal,
		"水电": model.DomainTypeEnergyHydro,
		"电网": model.DomainTypeEnergyGrid,
		"输配电": model.DomainTypeEnergyGrid,
	}

	for keyword, domainType := range energyTypes {
		if strings.Contains(textLower, strings.ToLower(keyword)) {
			types = append(types, domainType)
		}
	}

	return types
}
