package extractor

import (
	"financial-up-analyzer/internal/model"
	"io"
)

type Extractor interface {
	Extract(input interface{}) (*model.Content, error)
	Supports(sourceType model.SourceType) bool
}

type AudioExtractor interface {
	Extractor
	ExtractFromFile(path string) (*model.Content, error)
	ExtractFromReader(reader io.Reader, format string) (*model.Content, error)
}

type VideoExtractor interface {
	Extractor
	ExtractFromFile(path string) (*model.Content, error)
	ExtractFromReader(reader io.Reader, format string) (*model.Content, error)
}

type TextExtractor interface {
	Extractor
	ExtractFromFile(path string) (*model.Content, error)
	ExtractFromString(text string) (*model.Content, error)
}

type ImageExtractor interface {
	Extractor
	ExtractFromFile(path string) (*model.Content, error)
	ExtractFromReader(reader io.Reader, format string) (*model.Content, error)
}

type ExtractorFactory struct {
	audioExtractor AudioExtractor
	videoExtractor VideoExtractor
	textExtractor  TextExtractor
	imageExtractor ImageExtractor
}

func NewExtractorFactory(audio AudioExtractor, video VideoExtractor, text TextExtractor, image ImageExtractor) *ExtractorFactory {
	return &ExtractorFactory{
		audioExtractor: audio,
		videoExtractor: video,
		textExtractor:  text,
		imageExtractor: image,
	}
}

func (f *ExtractorFactory) GetExtractor(sourceType model.SourceType) Extractor {
	switch sourceType {
	case model.SourceTypeAudio:
		return f.audioExtractor
	case model.SourceTypeVideo:
		return f.videoExtractor
	case model.SourceTypeText:
		return f.textExtractor
	case model.SourceTypeImage:
		return f.imageExtractor
	default:
		return nil
	}
}
