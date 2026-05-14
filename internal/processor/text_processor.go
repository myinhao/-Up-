package processor

import (
	"financial-up-analyzer/internal/model"
	"strings"
)

type TextProcessor struct {
	enabled bool
}

func NewTextProcessor(enabled bool) *TextProcessor {
	return &TextProcessor{
		enabled: enabled,
	}
}

func (p *TextProcessor) Process(content *model.Content) (*model.Content, error) {
	if !p.enabled {
		return content, nil
	}

	if content.SourceType != model.SourceTypeText {
		return nil, ErrInvalidSourceType
	}

	if err := p.validateTextContent(content); err != nil {
		return nil, err
	}

	p.cleanAndNormalize(content)
	p.enrichTextMetadata(content)

	return content, nil
}

func (p *TextProcessor) validateTextContent(content *model.Content) error {
	if content.RawText == "" {
		return ErrEmptyContent
	}
	return nil
}

func (p *TextProcessor) cleanAndNormalize(content *model.Content) {
	text := strings.TrimSpace(content.RawText)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	for strings.Contains(text, "\n\n\n") {
		text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	}

	content.RawText = text
}

func (p *TextProcessor) enrichTextMetadata(content *model.Content) {
	wordCount := len([]rune(content.RawText))
	content.SetMetadata("word_count", wordCount)

	sentences := strings.Split(content.RawText, "。")
	sentenceCount := len(sentences)
	if content.RawText[len(content.RawText)-1:] == "。" {
		sentenceCount--
	}
	content.SetMetadata("sentence_count", sentenceCount)

	lines := strings.Split(content.RawText, "\n")
	lineCount := len(lines)
	content.SetMetadata("line_count", lineCount)
}
