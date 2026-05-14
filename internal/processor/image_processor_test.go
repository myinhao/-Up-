package processor

import (
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestImageProcessor_Process(t *testing.T) {
	processor := NewImageProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeImage,
		RawText:    "图片中识别的文字内容",
	}

	result, err := processor.Process(content)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	if result.ID != content.ID {
		t.Errorf("ID mismatch")
	}

	_, ok := result.GetMetadata("word_count")
	if !ok {
		t.Error("word_count metadata not set")
	}

	hasChart, ok := result.GetMetadata("has_chart")
	if !ok {
		t.Error("has_chart metadata not set")
	}

	if hasChart.(bool) != false {
		t.Errorf("has_chart = %v, want false", hasChart)
	}
}

func TestImageProcessor_Process_WithChart(t *testing.T) {
	processor := NewImageProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeImage,
		RawText:    "图表数据",
	}
	content.SetMetadata("chart_data", map[string]interface{}{"type": "line"})

	result, err := processor.Process(content)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	hasChart, ok := result.GetMetadata("has_chart")
	if !ok {
		t.Error("has_chart metadata not set")
	}

	if hasChart.(bool) != true {
		t.Errorf("has_chart = %v, want true", hasChart)
	}
}

func TestImageProcessor_Process_Disabled(t *testing.T) {
	processor := NewImageProcessor(false)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeImage,
		RawText:    "测试文本",
	}

	result, err := processor.Process(content)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	if result != content {
		t.Error("When disabled, should return original content")
	}
}

func TestImageProcessor_Process_InvalidSourceType(t *testing.T) {
	processor := NewImageProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeVideo,
		RawText:    "测试文本",
	}

	_, err := processor.Process(content)
	if err != ErrInvalidSourceType {
		t.Errorf("Expected ErrInvalidSourceType, got %v", err)
	}
}

func TestImageProcessor_Process_EmptyContent(t *testing.T) {
	processor := NewImageProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeImage,
		RawText:    "",
	}

	_, err := processor.Process(content)
	if err != ErrEmptyContent {
		t.Errorf("Expected ErrEmptyContent, got %v", err)
	}
}
