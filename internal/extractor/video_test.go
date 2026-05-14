package extractor

import (
	"testing"

	"financial-up-analyzer/internal/model"
)

func TestVideoExtractor_Supports(t *testing.T) {
	extractor := NewVideoExtractor(1, true)

	tests := []struct {
		name       string
		sourceType model.SourceType
		expected   bool
	}{
		{"video source", model.SourceTypeVideo, true},
		{"audio source", model.SourceTypeAudio, false},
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

func TestVideoExtractor_Extract_Disabled(t *testing.T) {
	extractor := NewVideoExtractor(1, false)

	_, err := extractor.Extract("test.mp4")
	if err == nil {
		t.Error("Extract() should return error when disabled")
	}
}

func TestVideoExtractor_FrameSampleRate(t *testing.T) {
	extractor := NewVideoExtractor(5, true)

	if extractor.(*videoExtractor).frameSampleRate != 5 {
		t.Error("FrameSampleRate not set correctly")
	}
}

func TestIsVideoFile(t *testing.T) {
	tests := []struct {
		ext      string
		expected bool
	}{
		{".mp4", true},
		{".avi", true},
		{".mkv", true},
		{".mov", true},
		{".mp3", false},
		{".txt", false},
		{".jpg", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			result := isVideoFile(tt.ext)
			if result != tt.expected {
				t.Errorf("isVideoFile(%s) = %v, want %v", tt.ext, result, tt.expected)
			}
		})
	}
}
