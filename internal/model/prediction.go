package model

import "time"

type Direction string

const (
	DirectionLong    Direction = "多"
	DirectionShort   Direction = "空"
	DirectionNeutral Direction = "中性"
)

type TimeHorizon string

const (
	TimeHorizonShort  TimeHorizon = "短期"
	TimeHorizonMedium TimeHorizon = "中期"
	TimeHorizonLong   TimeHorizon = "长期"
)

type Prediction struct {
	ID             string
	Up主ID         string
	ContentID      string
	Domain         Domain
	PredictionText string
	Target         string
	Direction      Direction
	TimeHorizon    TimeHorizon
	Confidence     float64
	CreatedAt      time.Time
	Verified       bool
	ActualResult   string
}

func NewPrediction(id, up主ID, contentID string, domain Domain, predictionText, target string, direction Direction, timeHorizon TimeHorizon, confidence float64) *Prediction {
	return &Prediction{
		ID:             id,
		Up主ID:         up主ID,
		ContentID:      contentID,
		Domain:         domain,
		PredictionText: predictionText,
		Target:         target,
		Direction:      direction,
		TimeHorizon:    timeHorizon,
		Confidence:     confidence,
		CreatedAt:      time.Now(),
		Verified:       false,
		ActualResult:   "",
	}
}

func (p *Prediction) MarkVerified(result string) {
	p.Verified = true
	p.ActualResult = result
}
