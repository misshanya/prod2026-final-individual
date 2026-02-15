package errorz

import "errors"

var (
	ErrExperimentNotFound        = errors.New("experiment not found")
	ErrCommentRequired           = errors.New("comment is required")
	ErrUnsupportedAction         = errors.New("unsupported action")
	ErrInvalidTargeting          = errors.New("invalid targeting")
	ErrInvalidValueType          = errors.New("invalid value type")
	ErrInvalidWeightSum          = errors.New("invalid weight sum")
	ErrActiveExperimentExists    = errors.New("active experiment already exists for the flag")
	ErrResultRequired            = errors.New("result is required for this action")
	ErrWinnerVariantRequired     = errors.New("winner variant is required for this action")
	ErrExperimentVariantNotFound = errors.New("experiment variant not found")
	ErrMetricNotFound            = errors.New("metric not found")
)
