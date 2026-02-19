package models

import "github.com/google/uuid"

type ExperimentReport struct {
	ExperimentID uuid.UUID
	Metrics      []MetricReport
}

type MetricReport struct {
	MetricID     uuid.UUID
	MetricKey    string
	MetricName   string
	MetricType   string
	IsPrimary    bool
	VariantStats []VariantStat
	TotalStats   VariantStat
}

type VariantStat struct {
	VariantID   uuid.UUID
	VariantName string
	IsControl   bool

	Impressions    int64
	Conversions    int64
	ConversionRate float64

	TotalValue   float64
	AverageValue float64

	Lift float64
}

type MetricDef struct {
	ID        uuid.UUID
	Key       string
	Name      string
	EventName string
	Type      string
	IsPrimary bool
}

type ExperimentMetricBind struct {
	MetricID  uuid.UUID
	IsPrimary bool
}
