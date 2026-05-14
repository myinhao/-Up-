package processor

import (
	"financial-up-analyzer/internal/model"
)

type AudioProcessor struct {
	enabled bool
}

func NewAudioProcessor(enabled bool) *AudioProcessor {
	return &AudioProcessor{
		enabled: enabled,
	}
}

func (p *AudioProcessor) Process(content *model.Content) (*model.Content, error) {
	if !p.enabled {
		return content, nil
	}

	if content.SourceType != model.SourceTypeAudio {
		return nil, ErrInvalidSourceType
	}

	if err := p.validateAudioContent(content); err != nil {
		return nil, err
	}

	p.enrichAudioMetadata(content)

	return content, nil
}

func (p *AudioProcessor) validateAudioContent(content *model.Content) error {
	if content.RawText == "" {
		return ErrEmptyContent
	}
	return nil
}

func (p *AudioProcessor) enrichAudioMetadata(content *model.Content) {
	wordCount := len([]rune(content.RawText))
	content.SetMetadata("word_count", wordCount)

	if filePath, ok := content.GetMetadata("file_path"); ok {
		content.SetMetadata("file_path", filePath)
	}
}
