package domain

import "financial-up-analyzer/internal/model"

type DomainClassifier interface {
	Classify(text string) ([]model.Domain, float64)
	IsPrediction(text string) bool
	GetDomainType(text string) []model.DomainType
}
