package processor

import (
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestVideoProcessor_Process(t *testing.T) {
	processor := NewVideoProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeVideo,
		RawText:    "这是一段测试视频的文本内容",
	}
	content.SetMetadata("frame_count", 10)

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

	frameCount, ok := result.GetMetadata("frame_count")
	if !ok {
		t.Error("frame_count metadata not set")
	}

	if frameCount.(int) != 10 {
		t.Errorf("frame_count = %d, want 10", frameCount)
	}
}

func TestVideoProcessor_Process_Disabled(t *testing.T) {
	processor := NewVideoProcessor(false)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeVideo,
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

func TestVideoProcessor_Process_InvalidSourceType(t *testing.T) {
	processor := NewVideoProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeAudio,
		RawText:    "测试文本",
	}

	_, err := processor.Process(content)
	if err != ErrInvalidSourceType {
		t.Errorf("Expected ErrInvalidSourceType, got %v", err)
	}
}

func TestVideoProcessor_Process_EmptyContent(t *testing.T) {
	processor := NewVideoProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeVideo,
		RawText:    "",
	}

	_, err := processor.Process(content)
	if err != ErrEmptyContent {
		t.Errorf("Expected ErrEmptyContent, got %v", err)
	}
}

func TestVideoProcessor_Process_HasFrames(t *testing.T) {
	processor := NewVideoProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeVideo,
		RawText:    "",
	}
	content.SetMetadata("frame_count", 20)

	result, err := processor.Process(content)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	if result == nil {
		t.Error("Result should not be nil")
	}
}
