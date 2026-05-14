package pipeline

import (
	"context"
	"testing"

	"financial-up-analyzer/internal/model"
)

type MockProcessor struct {
	enabled bool
}

func (p *MockProcessor) Process(content *model.Content) (*model.Content, error) {
	if !p.enabled {
		return content, nil
	}
	content.SetMetadata("processed", true)
	return content, nil
}

func TestPipeline_Process(t *testing.T) {
	mockProcessor := &MockProcessor{enabled: true}

	pipeline := NewPipeline(&PipelineConfig{
		Processors: map[model.SourceType]Processor{
			model.SourceTypeText: mockProcessor,
		},
		Repository: nil,
	})

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeText,
		RawText:    "这是一个测试内容。包含多个句子。这应该被处理。",
	}

	result, predictions, err := pipeline.Process(context.Background(), content)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	if result == nil {
		t.Fatal("Result should not be nil")
	}

	if result.ID != content.ID {
		t.Errorf("ID mismatch")
	}

	processed, ok := result.GetMetadata("processed")
	if !ok {
		t.Error("processed metadata should be set by processor")
	}

	if processed.(bool) != true {
		t.Error("processed should be true")
	}

	t.Logf("Predictions count: %d", len(predictions))
}

func TestPipeline_Process_NilContent(t *testing.T) {
	pipeline := NewPipeline(&PipelineConfig{})

	_, _, err := pipeline.Process(context.Background(), nil)
	if err == nil {
		t.Error("Process() should return error for nil content")
	}
}

func TestPipeline_Process_NoProcessor(t *testing.T) {
	pipeline := NewPipeline(&PipelineConfig{})

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeText,
		RawText:    "测试内容",
	}

	result, _, err := pipeline.Process(context.Background(), content)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	if result != content {
		t.Error("When no processor, should return original content")
	}
}

func TestPipeline_Process_DisabledProcessor(t *testing.T) {
	mockProcessor := &MockProcessor{enabled: false}

	pipeline := NewPipeline(&PipelineConfig{
		Processors: map[model.SourceType]Processor{
			model.SourceTypeText: mockProcessor,
		},
	})

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeText,
		RawText:    "测试内容",
	}

	result, _, err := pipeline.Process(context.Background(), content)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	if result != content {
		t.Error("When processor disabled, should return original content")
	}
}
