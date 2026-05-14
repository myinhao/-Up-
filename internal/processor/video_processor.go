package processor

import (
	"financial-up-analyzer/internal/model"
)

type VideoProcessor struct {
	enabled bool
}

func NewVideoProcessor(enabled bool) *VideoProcessor {
	return &VideoProcessor{
		enabled: enabled,
	}
}

func (p *VideoProcessor) Process(content *model.Content) (*model.Content, error) {
	if !p.enabled {
		return content, nil
	}

	if content.SourceType != model.SourceTypeVideo {
		return nil, ErrInvalidSourceType
	}

	if err := p.validateVideoContent(content); err != nil {
		return nil, err
	}

	p.enrichVideoMetadata(content)

	return content, nil
}

func (p *VideoProcessor) validateVideoContent(content *model.Content) error {
	_, hasFrames := content.GetMetadata("frame_count")
	
	if content.RawText == "" && !hasFrames {
		return ErrEmptyContent
	}
	return nil
}

func (p *VideoProcessor) enrichVideoMetadata(content *model.Content) {
	wordCount := len([]rune(content.RawText))
	content.SetMetadata("word_count", wordCount)

	if frameCount, ok := content.GetMetadata("frame_count"); ok {
		content.SetMetadata("frame_count", frameCount)
	}
}
