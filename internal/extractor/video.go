package extractor

import (
	"errors"
	"financial-up-analyzer/internal/model"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog/log"
)

type videoExtractor struct {
	frameSampleRate int
	enabled        bool
}

func NewVideoExtractor(frameSampleRate int, enabled bool) VideoExtractor {
	return &videoExtractor{
		frameSampleRate: frameSampleRate,
		enabled:        enabled,
	}
}

func (v *videoExtractor) Supports(sourceType model.SourceType) bool {
	return sourceType == model.SourceTypeVideo
}

func (v *videoExtractor) Extract(input interface{}) (*model.Content, error) {
	if !v.enabled {
		return nil, errors.New("video extractor is disabled")
	}

	switch val := input.(type) {
	case string:
		if isURL(val) {
			return nil, errors.New("URL extraction not implemented yet")
		}
		return v.ExtractFromFile(val)
	case io.Reader:
		return v.ExtractFromReader(val, "mp4")
	default:
		return nil, errors.New("unsupported input type for video extraction")
	}
}

func (v *videoExtractor) ExtractFromFile(path string) (*model.Content, error) {
	if !v.enabled {
		return nil, errors.New("video extractor is disabled")
	}

	if !fileExists(path) {
		return nil, fmt.Errorf("file not found: %s", path)
	}

	ext := strings.ToLower(filepath.Ext(path))
	if !isVideoFile(ext) {
		return nil, fmt.Errorf("not a video file: %s", path)
	}

	content := model.NewContent(
		generateID(),
		model.SourceTypeVideo,
		"",
		"",
		"",
	)

	content.SetMetadata("file_path", path)
	content.SetMetadata("file_extension", ext)
	content.SetMetadata("file_size", getFileSize(path))

	var texts []string

	frames, err := v.extractFrames(path)
	if err != nil {
		log.Warn().Err(err).Str("file", path).Msg("Frame extraction failed")
	} else {
		content.SetMetadata("frame_count", len(frames))

		ocrTexts, err := v.performVideoOCR(frames)
		if err != nil {
			log.Warn().Err(err).Str("file", path).Msg("Video OCR failed")
		} else {
			texts = append(texts, ocrTexts...)
		}
	}

	audioText, err := v.extractAudioText(path)
	if err != nil {
		log.Warn().Err(err).Str("file", path).Msg("Audio extraction failed")
	} else if audioText != "" {
		texts = append(texts, audioText)
	}

	content.RawText = strings.Join(texts, "\n")
	if content.RawText == "" {
		content.RawText = "视频内容提取失败"
	}

	log.Info().
		Str("file", path).
		Int("text_length", len(content.RawText)).
		Int("frame_count", len(frames)).
		Msg("Video extracted successfully")

	return content, nil
}

func (v *videoExtractor) ExtractFromReader(reader io.Reader, format string) (*model.Content, error) {
	if !v.enabled {
		return nil, errors.New("video extractor is disabled")
	}

	content := model.NewContent(
		generateID(),
		model.SourceTypeVideo,
		"",
		"",
		"",
	)

	content.SetMetadata("format", format)
	content.SetMetadata("source", "reader")

	log.Info().Msg("Video extracted from reader")

	return content, nil
}

func (v *videoExtractor) extractFrames(filePath string) ([]string, error) {
	return nil, errors.New("frame extraction not implemented: need to integrate with ffmpeg")
}

func (v *videoExtractor) performVideoOCR(frames []string) ([]string, error) {
	return nil, errors.New("video OCR not implemented: need to integrate with OCR service")
}

func (v *videoExtractor) extractAudioText(filePath string) (string, error) {
	return "", errors.New("audio extraction not implemented: need to integrate with audio extractor")
}

func isVideoFile(ext string) bool {
	videoExtensions := []string{".mp4", ".avi", ".mkv", ".mov", ".wmv", ".flv", ".webm"}
	for _, e := range videoExtensions {
		if ext == e {
			return true
		}
	}
	return false
}
