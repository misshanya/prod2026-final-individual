package models

import (
	"time"

	"github.com/google/uuid"
)

type Learning struct {
	ExperimentID  uuid.UUID
	Hypothesis    string
	PrimaryMetric string
	ResultType    string
	Comment       string
	Tags          []string
	CreatedAt     time.Time
}

type LearningSummary struct {
	ExperimentID   uuid.UUID
	ExperimentName string
	FlagKey        string
	Hypothesis     string
	ResultType     string
	Tags           []string
	Comment        string
	CreatedAt      time.Time
}

type SimilarLearning struct {
	ExperimentID   uuid.UUID
	ExperimentName string
	ResultType     string
	Hypothesis     string
}
