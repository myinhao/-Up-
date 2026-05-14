package model

import "time"

type SourceType string

const (
	SourceTypeAudio SourceType = "audio"
	SourceTypeVideo SourceType = "video"
	SourceTypeText  SourceType = "text"
	SourceTypeImage SourceType = "image"
)

type Content struct {
	ID         string
	SourceType SourceType
	Up主ID     string
	Platform   string
	RawText    string
	Timestamp  time.Time
	Metadata   map[string]interface{}
}

func NewContent(id string, sourceType SourceType, up主ID, platform, rawText string) *Content {
	return &Content{
		ID:         id,
		SourceType: sourceType,
		Up主ID:     up主ID,
		Platform:   platform,
		RawText:    rawText,
		Timestamp:  time.Now(),
		Metadata:   make(map[string]interface{}),
	}
}

func (c *Content) SetMetadata(key string, value interface{}) {
	if c.Metadata == nil {
		c.Metadata = make(map[string]interface{})
	}
	c.Metadata[key] = value
}

func (c *Content) GetMetadata(key string) (interface{}, bool) {
	if c.Metadata == nil {
		return nil, false
	}
	val, ok := c.Metadata[key]
	return val, ok
}
