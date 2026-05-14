package model

type Domain string

const (
	DomainEnergy     Domain = "能源"
	DomainTech       Domain = "科技"
	DomainFinance    Domain = "金融"
	DomainRealEstate Domain = "房地产"
	DomainCustom     Domain = "自定义"
)

type DomainType int

const (
	DomainTypeEnergySolar DomainType = iota
	DomainTypeEnergyWind
	DomainTypeEnergyStorage
	DomainTypeEnergyNuclear
	DomainTypeEnergyThermal
	DomainTypeEnergyHydro
	DomainTypeEnergyGrid
	DomainTypeTechSemiconductor
	DomainTypeTechAI
	DomainTypeTechEV
	DomainTypeTechConsumer
	DomainTypeFinanceStock
	DomainTypeFinanceBond
	DomainTypeFinanceFund
	DomainTypeFinanceFX
	DomainTypeRealEstateResidential
	DomainTypeRealEstateCommercial
)

type DomainClassifier interface {
	Classify(text string) ([]Domain, float64)
	IsPrediction(text string) bool
	GetDomainType(text string) []DomainType
}

type DomainInfo struct {
	Name     string
	Types    []DomainType
	Keywords []string
}
