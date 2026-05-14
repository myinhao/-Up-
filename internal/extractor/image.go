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

type imageExtractor struct {
	enabled bool
}

func NewImageExtractor(enabled bool) ImageExtractor {
	return &imageExtractor{
		enabled: enabled,
	}
}

func (i *imageExtractor) Supports(sourceType model.SourceType) bool {
	return sourceType == model.SourceTypeImage
}

func (i *imageExtractor) Extract(input interface{}) (*model.Content, error) {
	if !i.enabled {
		return nil, errors.New("image extractor is disabled")
	}

	switch val := input.(type) {
	case string:
		return i.ExtractFromFile(val)
	case io.Reader:
		return i.ExtractFromReader(val, "png")
	default:
		return nil, errors.New("unsupported input type for image extraction")
	}
}

func (i *imageExtractor) ExtractFromFile(path string) (*model.Content, error) {
	if !i.enabled {
		return nil, errors.New("image extractor is disabled")
	}

	if !fileExists(path) {
		return nil, fmt.Errorf("file not found: %s", path)
	}

	ext := strings.ToLower(filepath.Ext(path))
	if !isImageFile(ext) {
		return nil, fmt.Errorf("not an image file: %s", path)
	}

	content := model.NewContent(
		generateID(),
		model.SourceTypeImage,
		"",
		"",
		"",
	)

	content.SetMetadata("file_path", path)
	content.SetMetadata("file_extension", ext)
	content.SetMetadata("file_size", getFileSize(path))

	extractedText, err := i.performOCR(path)
	if err != nil {
		log.Warn().Err(err).Str("file", path).Msg("OCR failed")
		content.RawText = "图片文字识别失败"
	} else {
		content.RawText = extractedText
	}

	chartData, err := i.analyzeChart(path)
	if err != nil {
		log.Warn().Err(err).Str("file", path).Msg("Chart analysis failed")
	} else if chartData != nil {
		content.SetMetadata("chart_data", chartData)
	}

	log.Info().
		Str("file", path).
		Int("text_length", len(content.RawText)).
		Msg("Image extracted successfully")

	return content, nil
}

func (i *imageExtractor) ExtractFromReader(reader io.Reader, format string) (*model.Content, error) {
	if !i.enabled {
		return nil, errors.New("image extractor is disabled")
	}

	content := model.NewContent(
		generateID(),
		model.SourceTypeImage,
		"",
		"",
		"",
	)

	content.SetMetadata("format", format)
	content.SetMetadata("source", "reader")

	log.Info().Msg("Image extracted from reader")

	return content, nil
}

func (i *imageExtractor) performOCR(filePath string) (string, error) {
	return "", errors.New("OCR not implemented: need to integrate with PaddleOCR or Tesseract")
}

func (i *imageExtractor) analyzeChart(filePath string) (map[string]interface{}, error) {
	return nil, errors.New("chart analysis not implemented: need to integrate with chart recognition service")
}

func isImageFile(ext string) bool {
	imageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".tiff", ".svg"}
	for _, e := range imageExtensions {
		if ext == e {
			return true
		}
	}
	return false
}
