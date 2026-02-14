package models

import (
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
	ID            uuid.UUID // айдишник конкретной версии эксперимента
	ExperimentID  uuid.UUID // айдишник самого эксперимента
	FlagKey       string
	OwnerID       uuid.UUID
	Name          string
	Status        ExperimentStatus
	Version       int32
	Traffic       int16
	Targeting     string // DSL-выражение
	Variants      []Variant
	ReviewComment *string // коммент в случае отклонения на ревью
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
