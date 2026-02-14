package errorz

import "errors"

var (
	ErrExperimentNotFound = errors.New("experiment not found")
	ErrCommentRequired    = errors.New("comment is required")
	ErrUnsupportedAction  = errors.New("unsupported action")
	ErrInvalidTargeting   = errors.New("invalid targeting")
)
