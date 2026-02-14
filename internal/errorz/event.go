package errorz

import "errors"

var (
	ErrUnknownEventType       = errors.New("unknown event type")
	ErrEventTypeAlreadyExists = errors.New("event type already exists")
)
