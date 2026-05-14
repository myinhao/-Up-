package processor

import "errors"

var (
	ErrInvalidSourceType = errors.New("invalid source type for this processor")
	ErrEmptyContent      = errors.New("content is empty")
	ErrProcessorDisabled = errors.New("processor is disabled")
)
