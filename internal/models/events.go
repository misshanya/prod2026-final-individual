package models

import (
	"time"

	"github.com/google/uuid"
)

type CustomEvent struct {
	ID         uuid.UUID
	EventName  string
	DecisionID uuid.UUID
	SubjectKey string
	Value      *float64 // может не быть, если например событие button_clicked
	Metadata   *map[string]any
	Timestamp  time.Time
}

type ExposureEvent struct {
	DecisionID   uuid.UUID
	SubjectKey   string
	ExperimentID *uuid.UUID // может не быть
	VariantID    *uuid.UUID // может не быть
	Metadata     *map[string]any
	Timestamp    time.Time
}

type EventType struct {
	ID          uuid.UUID
	Name        string // например button_clicked
	Description *string
	IsActive    bool
	CreatedAt   time.Time
}
