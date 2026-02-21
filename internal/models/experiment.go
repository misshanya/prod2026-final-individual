package models

import (
	"time"

	"github.com/google/uuid"
)

type ExperimentStatus string

const (
	ExperimentStatusDraft    ExperimentStatus = "DRAFT"
	ExperimentStatusReview   ExperimentStatus = "REVIEW"
	ExperimentStatusApproved ExperimentStatus = "APPROVED"
	ExperimentStatusRunning  ExperimentStatus = "RUNNING"
	ExperimentStatusPaused   ExperimentStatus = "PAUSED"
	ExperimentStatusFinished ExperimentStatus = "FINISHED"
	ExperimentStatusArchived ExperimentStatus = "ARCHIVED"
	ExperimentStatusRejected ExperimentStatus = "REJECTED"
)

type Variant struct {
	ID           uuid.UUID
	ExperimentID uuid.UUID
	Name         string
	Value        string
	Weight       int16
	IsControl    bool
}

type Experiment struct {
	ID              uuid.UUID // айдишник конкретной версии эксперимента
	ExperimentID    uuid.UUID // айдишник самого эксперимента
	FlagKey         string
	OwnerID         uuid.UUID
	Name            string
	Status          ExperimentStatus
	Version         int32
	Traffic         int16
	Targeting       string // DSL-выражение
	Variants        []Variant
	Comment         *string    // коммент в случае отклонения на ревью или финиша
	ResultType      *string    // ROLLOUT, ROLLBACK, NO_EFFECT
	WinnerVariantID *uuid.UUID // id победившего варианта, если финишировали
	FinishedAt      *time.Time
	Metrics         *[]MetricDef
}

type Action string

const (
	ActionSubmit  Action = "SUBMIT"
	ActionApprove Action = "APPROVE"
	ActionReject  Action = "REJECT"
	ActionStart   Action = "START"
	ActionPause   Action = "PAUSE"
	ActionFinish  Action = "FINISH"
	ActionArchive Action = "ARCHIVE"
)

type ExperimentResult struct {
	Type            string
	WinnerVariantID *uuid.UUID
	Hypothesis      string
	PrimaryMetric   string
	Tags            []string
}

type Metric struct {
	ID          uuid.UUID
	Key         string
	Name        string
	EventName   string
	Type        string
	Description *string
}
