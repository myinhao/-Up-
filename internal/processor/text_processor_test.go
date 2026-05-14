package processor

import (
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestTextProcessor_Process(t *testing.T) {
	processor := NewTextProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeText,
		RawText:    "这是第一句话。这是第二句话。这是第三句话。",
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

	sentenceCount, ok := result.GetMetadata("sentence_count")
	if !ok {
		t.Error("sentence_count metadata not set")
	}

	if sentenceCount.(int) != 4 {
		t.Errorf("sentence_count = %d, want 4", sentenceCount)
	}
}

func TestTextProcessor_Process_Disabled(t *testing.T) {
	processor := NewTextProcessor(false)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeText,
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

func TestTextProcessor_Process_InvalidSourceType(t *testing.T) {
	processor := NewTextProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeImage,
		RawText:    "测试文本",
	}

	_, err := processor.Process(content)
	if err != ErrInvalidSourceType {
		t.Errorf("Expected ErrInvalidSourceType, got %v", err)
	}
}

func TestTextProcessor_Process_EmptyContent(t *testing.T) {
	processor := NewTextProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeText,
		RawText:    "",
	}

	_, err := processor.Process(content)
	if err != ErrEmptyContent {
		t.Errorf("Expected ErrEmptyContent, got %v", err)
	}
}

func TestTextProcessor_CleanAndNormalize(t *testing.T) {
	processor := NewTextProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeText,
		RawText:    "文本内容\r\n\r\n\r\n更多内容\r",
	}

	processor.cleanAndNormalize(content)

	expected := "文本内容\n\n更多内容"
	if content.RawText != expected {
		t.Errorf("Cleaned text = %q, want %q", content.RawText, expected)
	}
}

func TestTextProcessor_EnrichTextMetadata(t *testing.T) {
	processor := NewTextProcessor(true)

	content := &model.Content{
		ID:         "test-123",
		SourceType: model.SourceTypeText,
		RawText:    "第一句。第二句。第三句。",
	}

	processor.enrichTextMetadata(content)

	_, ok := content.GetMetadata("word_count")
	if !ok {
		t.Error("word_count not set")
	}

	sentenceCount, ok := content.GetMetadata("sentence_count")
	if !ok {
		t.Error("sentence_count not set")
	}

	_, ok = content.GetMetadata("line_count")
	if !ok {
		t.Error("line_count not set")
	}

	if sentenceCount.(int) != 4 {
		t.Errorf("sentence_count = %d, want 4", sentenceCount)
	}
}
