package storage

import (
	"os"
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestSQLiteRepository_SaveContent(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	repo, err := NewSQLiteRepository(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}
	defer repo.Close()

	content := model.NewContent(
		"test-123",
		model.SourceTypeText,
		"up主-1",
		"bilibili",
		"这是一段测试内容",
	)

	err = repo.SaveContent(content)
	if err != nil {
		t.Fatalf("SaveContent() error = %v", err)
	}
}

func TestSQLiteRepository_SavePrediction(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	repo, err := NewSQLiteRepository(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}
	defer repo.Close()

	prediction := model.NewPrediction(
		"pred-123",
		"up主-1",
		"content-1",
		model.DomainEnergy,
		"预计光伏行业会上涨",
		"光伏",
		model.DirectionLong,
		model.TimeHorizonMedium,
		0.85,
	)

	err = repo.SavePrediction(prediction)
	if err != nil {
		t.Fatalf("SavePrediction() error = %v", err)
	}
}

func TestSQLiteRepository_GetPredictionsByUp主(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	repo, err := NewSQLiteRepository(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}
	defer repo.Close()

	prediction := model.NewPrediction(
		"pred-123",
		"up主-1",
		"content-1",
		model.DomainEnergy,
		"预计光伏行业会上涨",
		"光伏",
		model.DirectionLong,
		model.TimeHorizonMedium,
		0.85,
	)

	err = repo.SavePrediction(prediction)
	if err != nil {
		t.Fatalf("SavePrediction() error = %v", err)
	}

	predictions, err := repo.GetPredictionsByUp主("up主-1")
	if err != nil {
		t.Fatalf("GetPredictionsByUp主() error = %v", err)
	}

	if len(predictions) != 1 {
		t.Errorf("Expected 1 prediction, got %d", len(predictions))
	}
}

func TestSQLiteRepository_GetPredictionsByDomain(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	repo, err := NewSQLiteRepository(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}
	defer repo.Close()

	prediction := model.NewPrediction(
		"pred-123",
		"up主-1",
		"content-1",
		model.DomainTech,
		"预计AI行业会发展",
		"AI",
		model.DirectionLong,
		model.TimeHorizonMedium,
		0.90,
	)

	err = repo.SavePrediction(prediction)
	if err != nil {
		t.Fatalf("SavePrediction() error = %v", err)
	}

	predictions, err := repo.GetPredictionsByDomain(model.DomainTech)
	if err != nil {
		t.Fatalf("GetPredictionsByDomain() error = %v", err)
	}

	if len(predictions) != 1 {
		t.Errorf("Expected 1 prediction, got %d", len(predictions))
	}
}

func TestSQLiteRepository_EmptyResults(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	repo, err := NewSQLiteRepository(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}
	defer repo.Close()

	predictions, err := repo.GetPredictionsByUp主("nonexistent")
	if err != nil {
		t.Fatalf("GetPredictionsByUp主() error = %v", err)
	}

	if len(predictions) != 0 {
		t.Errorf("Expected 0 predictions, got %d", len(predictions))
	}
}
