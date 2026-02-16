package models

import (
	"time"

	"github.com/google/uuid"
)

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

type GuardRailTriggerLog struct {
	ID             uuid.UUID
	GuardRailID    uuid.UUID
	ExperimentID   uuid.UUID
	MetricValue    float64
	ThresholdValue float64
	TriggeredAt    time.Time
}
