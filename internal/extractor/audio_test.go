package extractor

import (
	"os"
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestAudioExtractor_Supports(t *testing.T) {
	extractor := NewAudioExtractor("", true)

	tests := []struct {
		name      string
		sourceType model.SourceType
		expected  bool
	}{
		{"audio source", model.SourceTypeAudio, true},
		{"video source", model.SourceTypeVideo, false},
		{"text source", model.SourceTypeText, false},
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

func TestAudioExtractor_Extract_Disabled(t *testing.T) {
	extractor := NewAudioExtractor("", false)

	_, err := extractor.Extract("test.mp3")
	if err == nil {
		t.Error("Extract() should return error when disabled")
	}
}

func TestAudioExtractor_Extract_FileNotFound(t *testing.T) {
	extractor := NewAudioExtractor("", true)

	_, err := extractor.Extract("nonexistent.mp3")
	if err == nil {
		t.Error("Extract() should return error when file not found")
	}
}

func TestAudioExtractor_Extract_InvalidFileType(t *testing.T) {
	extractor := NewAudioExtractor("", true)

	tmpFile, err := os.CreateTemp("", "test*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	_, err = extractor.Extract(tmpFile.Name())
	if err == nil {
		t.Error("Extract() should return error for non-audio file")
	}
}

func TestAudioExtractor_ExtractFromFile(t *testing.T) {
	extractor := NewAudioExtractor("", true)

	tmpFile, err := os.CreateTemp("", "test*.mp3")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte("fake audio data")); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	content, err := extractor.ExtractFromFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("ExtractFromFile() error = %v", err)
	}

	if content.SourceType != model.SourceTypeAudio {
		t.Errorf("SourceType = %v, want %v", content.SourceType, model.SourceTypeAudio)
	}

	if content.ID == "" {
		t.Error("ID should not be empty")
	}
}

func TestIsAudioFile(t *testing.T) {
	tests := []struct {
		ext      string
		expected bool
	}{
		{".mp3", true},
		{".wav", true},
		{".m4a", true},
		{".flac", true},
		{".txt", false},
		{".jpg", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			result := isAudioFile(tt.ext)
			if result != tt.expected {
				t.Errorf("isAudioFile(%s) = %v, want %v", tt.ext, result, tt.expected)
			}
		})
	}
}

func TestGenerateID(t *testing.T) {
	id1 := generateID()
	id2 := generateID()

	if id1 == "" {
		t.Error("generateID() should not return empty string")
	}

	if id1 == id2 {
		t.Error("generateID() should generate unique IDs")
	}

	if len(id1) != 32 {
		t.Errorf("generateID() length = %d, want 32", len(id1))
	}
}
