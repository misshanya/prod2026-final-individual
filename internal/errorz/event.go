package errorz

import "errors"

var (
	ErrUnknownEventType = errors.New("unknown event type")
)
