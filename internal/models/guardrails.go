package models

import "github.com/google/uuid"

type GuardRail struct {
	ID            uuid.UUID
	ExperimentID  uuid.UUID // именно кроссверсионный айди
	MetricID      uuid.UUID
	Threshold     float64
	ThresholdType string // upper или lower
	WindowSeconds int32
	Action        string // PAUSE или ROLLBACK
}

type GuardRailForWorker struct {
	GuardRail
	EventName  string
	MetricType string
}
