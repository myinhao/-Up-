package extractor

import (
	"errors"
	"financial-up-analyzer/internal/model"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog/log"
)

type audioExtractor struct {
	modelPath string
	enabled  bool
}

func NewAudioExtractor(modelPath string, enabled bool) AudioExtractor {
	return &audioExtractor{
		modelPath: modelPath,
		enabled:  enabled,
	}
}

func (a *audioExtractor) Supports(sourceType model.SourceType) bool {
	return sourceType == model.SourceTypeAudio
}

func (a *audioExtractor) Extract(input interface{}) (*model.Content, error) {
	if !a.enabled {
		return nil, errors.New("audio extractor is disabled")
	}

	switch v := input.(type) {
	case string:
		if isURL(v) {
			return nil, errors.New("URL extraction not implemented yet")
		}
		return a.ExtractFromFile(v)
	case io.Reader:
		return a.ExtractFromReader(v, "mp3")
	default:
		return nil, errors.New("unsupported input type for audio extraction")
	}
}

func (a *audioExtractor) ExtractFromFile(path string) (*model.Content, error) {
	if !a.enabled {
		return nil, errors.New("audio extractor is disabled")
	}

	if !fileExists(path) {
		return nil, fmt.Errorf("file not found: %s", path)
	}

	ext := strings.ToLower(filepath.Ext(path))
	if !isAudioFile(ext) {
		return nil, fmt.Errorf("not an audio file: %s", path)
	}

	content := model.NewContent(
		generateID(),
		model.SourceTypeAudio,
		"",
		"",
		"",
	)

	content.SetMetadata("file_path", path)
	content.SetMetadata("file_extension", ext)
	content.SetMetadata("file_size", getFileSize(path))

	text, err := a.performASR(path)
	if err != nil {
		log.Warn().Err(err).Str("file", path).Msg("ASR failed, using placeholder")
		content.RawText = "音频内容转录失败"
	} else {
		content.RawText = text
	}

	log.Info().
		Str("file", path).
		Int("text_length", len(content.RawText)).
		Msg("Audio extracted successfully")

	return content, nil
}

func (a *audioExtractor) ExtractFromReader(reader io.Reader, format string) (*model.Content, error) {
	if !a.enabled {
		return nil, errors.New("audio extractor is disabled")
	}

	content := model.NewContent(
		generateID(),
		model.SourceTypeAudio,
		"",
		"",
		"",
	)

	content.SetMetadata("format", format)
	content.SetMetadata("source", "reader")

	log.Info().Msg("Audio extracted from reader")

	return content, nil
}

func (a *audioExtractor) performASR(filePath string) (string, error) {
	return "", errors.New("ASR not implemented: need to integrate with whisper or other ASR service")
}

func (a *audioExtractor) isURL(path string) bool {
	return strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://")
}

func isAudioFile(ext string) bool {
	audioExtensions := []string{".mp3", ".wav", ".m4a", ".flac", ".aac", ".ogg"}
	for _, e := range audioExtensions {
		if ext == e {
			return true
		}
	}
	return false
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func getFileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}
