package processor

import (
	"financial-up-analyzer/internal/model"
)

type ImageProcessor struct {
	enabled bool
}

func NewImageProcessor(enabled bool) *ImageProcessor {
	return &ImageProcessor{
		enabled: enabled,
	}
}

func (p *ImageProcessor) Process(content *model.Content) (*model.Content, error) {
	if !p.enabled {
		return content, nil
	}

	if content.SourceType != model.SourceTypeImage {
		return nil, ErrInvalidSourceType
	}

	if err := p.validateImageContent(content); err != nil {
		return nil, err
	}

	p.enrichImageMetadata(content)

	return content, nil
}

func (p *ImageProcessor) validateImageContent(content *model.Content) error {
	_, hasChart := content.GetMetadata("chart_data")
	
	if content.RawText == "" && !hasChart {
		return ErrEmptyContent
	}
	return nil
}

func (p *ImageProcessor) enrichImageMetadata(content *model.Content) {
	wordCount := len([]rune(content.RawText))
	content.SetMetadata("word_count", wordCount)

	if chartData, ok := content.GetMetadata("chart_data"); ok {
		content.SetMetadata("has_chart", true)
		content.SetMetadata("chart_data", chartData)
	} else {
		content.SetMetadata("has_chart", false)
	}
}
