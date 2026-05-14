package extractor

import (
	"bufio"
	"errors"
	"financial-up-analyzer/internal/model"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/rs/zerolog/log"
)

type textExtractor struct {
	enabled bool
}

func NewTextExtractor(enabled bool) TextExtractor {
	return &textExtractor{
		enabled: enabled,
	}
}

func (t *textExtractor) Supports(sourceType model.SourceType) bool {
	return sourceType == model.SourceTypeText
}

func (t *textExtractor) Extract(input interface{}) (*model.Content, error) {
	if !t.enabled {
		return nil, errors.New("text extractor is disabled")
	}

	switch val := input.(type) {
	case string:
		if fileExists(val) {
			return t.ExtractFromFile(val)
		}
		return t.ExtractFromString(val)
	case io.Reader:
		return t.extractFromIOReader(val)
	default:
		return nil, errors.New("unsupported input type for text extraction")
	}
}

func (t *textExtractor) ExtractFromFile(path string) (*model.Content, error) {
	if !t.enabled {
		return nil, errors.New("text extractor is disabled")
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var rawText strings.Builder
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		cleanedLine := t.cleanText(line)
		if cleanedLine != "" {
			rawText.WriteString(cleanedLine)
			rawText.WriteString("\n")
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	content := model.NewContent(
		generateID(),
		model.SourceTypeText,
		"",
		"",
		rawText.String(),
	)

	content.SetMetadata("file_path", path)
	content.SetMetadata("source", "file")

	log.Info().
		Str("file", path).
		Int("text_length", len(content.RawText)).
		Msg("Text extracted from file")

	return content, nil
}

func (t *textExtractor) ExtractFromString(text string) (*model.Content, error) {
	if !t.enabled {
		return nil, errors.New("text extractor is disabled")
	}

	cleanedText := t.cleanText(text)

	content := model.NewContent(
		generateID(),
		model.SourceTypeText,
		"",
		"",
		cleanedText,
	)

	content.SetMetadata("source", "string")

	log.Info().
		Int("text_length", len(cleanedText)).
		Msg("Text extracted from string")

	return content, nil
}

func (t *textExtractor) extractFromIOReader(reader io.Reader) (*model.Content, error) {
	if !t.enabled {
		return nil, errors.New("text extractor is disabled")
	}

	var rawText strings.Builder
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		cleanedLine := t.cleanText(line)
		if cleanedLine != "" {
			rawText.WriteString(cleanedLine)
			rawText.WriteString("\n")
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read input: %w", err)
	}

	content := model.NewContent(
		generateID(),
		model.SourceTypeText,
		"",
		"",
		rawText.String(),
	)

	content.SetMetadata("source", "reader")

	log.Info().
		Int("text_length", len(content.RawText)).
		Msg("Text extracted from reader")

	return content, nil
}

func (t *textExtractor) cleanText(text string) string {
	text = removeHTMLTags(text)
	text = removeExtraWhitespace(text)
	text = removeSpecialCharacters(text)

	return strings.TrimSpace(text)
}

func removeHTMLTags(text string) string {
	re := regexp.MustCompile(`<[^>]*>`)
	return re.ReplaceAllString(text, "")
}

func removeExtraWhitespace(text string) string {
	space := regexp.MustCompile(`\s+`)
	return space.ReplaceAllString(text, " ")
}

func removeSpecialCharacters(text string) string {
	re := regexp.MustCompile(`[^\p{L}\p{N}\p{P}\p{Z}]`)
	return re.ReplaceAllString(text, " ")
}
