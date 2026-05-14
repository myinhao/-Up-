package analyzer

import (
	"context"
	"financial-up-analyzer/internal/model"
)

type Analyzer interface {
	Analyze(ctx context.Context, content *model.Content) (*AnalysisResult, error)
	Name() string
}

type AnalysisResult struct {
	Sentiment Sentiment
	Topics    []Topic
	Entities  []Entity
}

type Sentiment struct {
	Label      string
	Score      float64
	Confidence float64
}

type Topic struct {
	Name       string
	Confidence float64
}

type Entity struct {
	Name     string
	Type     string
	Position int
}
