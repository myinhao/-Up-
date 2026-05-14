package extractor

import (
	"os"
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestImageExtractor_Supports(t *testing.T) {
	extractor := NewImageExtractor(true)

	tests := []struct {
		name       string
		sourceType model.SourceType
		expected   bool
	}{
		{"image source", model.SourceTypeImage, true},
		{"audio source", model.SourceTypeAudio, false},
		{"video source", model.SourceTypeVideo, false},
		{"text source", model.SourceTypeText, false},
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

func TestImageExtractor_Extract_Disabled(t *testing.T) {
	extractor := NewImageExtractor(false)

	_, err := extractor.Extract("test.jpg")
	if err == nil {
		t.Error("Extract() should return error when disabled")
	}
}

func TestImageExtractor_Extract_InvalidFileType(t *testing.T) {
	extractor := NewImageExtractor(true)

	tmpFile, err := os.CreateTemp("", "test*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	_, err = extractor.Extract(tmpFile.Name())
	if err == nil {
		t.Error("Extract() should return error for non-image file")
	}
}

func TestImageExtractor_ExtractFromFile(t *testing.T) {
	extractor := NewImageExtractor(true)

	tmpFile, err := os.CreateTemp("", "test*.jpg")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte("fake image data")); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	content, err := extractor.ExtractFromFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("ExtractFromFile() error = %v", err)
	}

	if content.SourceType != model.SourceTypeImage {
		t.Errorf("SourceType = %v, want %v", content.SourceType, model.SourceTypeImage)
	}

	if content.ID == "" {
		t.Error("ID should not be empty")
	}
}

func TestImageExtractor_Extract_FileNotFound(t *testing.T) {
	extractor := NewImageExtractor(true)

	_, err := extractor.ExtractFromFile("nonexistent.jpg")
	if err == nil {
		t.Error("ExtractFromFile() should return error when file not found")
	}
}

func TestIsImageFile(t *testing.T) {
	tests := []struct {
		ext      string
		expected bool
	}{
		{".jpg", true},
		{".jpeg", true},
		{".png", true},
		{".gif", true},
		{".bmp", true},
		{".webp", true},
		{".mp3", false},
		{".txt", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			result := isImageFile(tt.ext)
			if result != tt.expected {
				t.Errorf("isImageFile(%s) = %v, want %v", tt.ext, result, tt.expected)
			}
		})
	}
}
