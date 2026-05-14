package processor

import (
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestAudioProcessor_Process(t *testing.T) {
	processor := NewAudioProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeAudio,
		RawText:    "这是一段测试音频的文本内容",
	}

	result, err := processor.Process(content)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	if result.ID != content.ID {
		t.Errorf("ID mismatch")
	}

	wordCount, ok := result.GetMetadata("word_count")
	if !ok {
		t.Error("word_count metadata not set")
	}

	if wordCount.(int) != 13 {
		t.Errorf("word_count = %d, want 13", wordCount)
	}
}

func TestAudioProcessor_Process_Disabled(t *testing.T) {
	processor := NewAudioProcessor(false)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeAudio,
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

func TestAudioProcessor_Process_InvalidSourceType(t *testing.T) {
	processor := NewAudioProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeText,
		RawText:    "测试文本",
	}

	_, err := processor.Process(content)
	if err != ErrInvalidSourceType {
		t.Errorf("Expected ErrInvalidSourceType, got %v", err)
	}
}

func TestAudioProcessor_Process_EmptyContent(t *testing.T) {
	processor := NewAudioProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeAudio,
		RawText:    "",
	}

	_, err := processor.Process(content)
	if err != ErrEmptyContent {
		t.Errorf("Expected ErrEmptyContent, got %v", err)
	}
}
