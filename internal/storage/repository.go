package storage

import (
	"financial-up-analyzer/internal/model"
)

type Repository interface {
	SaveContent(content *model.Content) error
	SavePrediction(prediction *model.Prediction) error
	GetUp主ByID(id string) (*model.Up主, error)
	GetPredictionsByUp主(up主ID string) ([]*model.Prediction, error)
	GetPredictionsByDomain(domain model.Domain) ([]*model.Prediction, error)
}
