package extractor

import (
	"os"
	"strings"
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestTextExtractor_Supports(t *testing.T) {
	extractor := NewTextExtractor(true)

	tests := []struct {
		name       string
		sourceType model.SourceType
		expected   bool
	}{
		{"text source", model.SourceTypeText, true},
		{"audio source", model.SourceTypeAudio, false},
		{"video source", model.SourceTypeVideo, false},
		{"image source", model.SourceTypeImage, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractor.Supports(tt.sourceType)
			if result != tt.expected {
				t.Errorf("Supports() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestTextExtractor_Extract_Disabled(t *testing.T) {
	extractor := NewTextExtractor(false)

	_, err := extractor.Extract("test content")
	if err == nil {
		t.Error("Extract() should return error when disabled")
	}
}

func TestTextExtractor_ExtractFromString(t *testing.T) {
	extractor := NewTextExtractor(true)

	content, err := extractor.ExtractFromString("测试文本内容")
	if err != nil {
		t.Fatalf("ExtractFromString() error = %v", err)
	}

	if content.SourceType != model.SourceTypeText {
		t.Errorf("SourceType = %v, want %v", content.SourceType, model.SourceTypeText)
	}

	if content.RawText != "测试文本内容" {
		t.Errorf("RawText = %v, want %v", content.RawText, "测试文本内容")
	}
}

func TestTextExtractor_ExtractFromString_WithHTML(t *testing.T) {
	extractor := NewTextExtractor(true)

	content, err := extractor.ExtractFromString("<p>测试</p>文本<span>内容</span>")
	if err != nil {
		t.Fatalf("ExtractFromString() error = %v", err)
	}

	if strings.Contains(content.RawText, "<") || strings.Contains(content.RawText, ">") {
		t.Error("HTML tags should be removed")
	}
}

func TestTextExtractor_ExtractFromFile(t *testing.T) {
	extractor := NewTextExtractor(true)

	tmpFile, err := os.CreateTemp("", "test*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	testContent := "这是测试文本内容"
	if _, err := tmpFile.Write([]byte(testContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	content, err := extractor.ExtractFromFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("ExtractFromFile() error = %v", err)
	}

	if content.SourceType != model.SourceTypeText {
		t.Errorf("SourceType = %v, want %v", content.SourceType, model.SourceTypeText)
	}
}

func TestTextExtractor_Extract_FileNotFound(t *testing.T) {
	extractor := NewTextExtractor(true)

	_, err := extractor.ExtractFromFile("nonexistent.txt")
	if err == nil {
		t.Error("ExtractFromFile() should return error when file not found")
	}
}

func TestCleanText(t *testing.T) {
	extractor := NewTextExtractor(true)

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"normal text", "正常文本内容", "正常文本内容"},
		{"with html", "<p>文本</p>", "文本"},
		{"multiple spaces", "文本   内容", "文本 内容"},
		{"with newlines", "文本\n\n内容", "文本 内容"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractor.(*textExtractor).cleanText(tt.input)
			if result != tt.expected {
				t.Errorf("cleanText(%s) = %s, want %s", tt.input, result, tt.expected)
			}
		})
	}
}
