package experiments

import (
	"context"
	"fmt"
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/oapi-codegen/runtime/types"
)

type service interface {
	CreateExperiment(ctx context.Context, flagKey, name string, traffic int16, targeting *string, variants []models.Variant, ownerId uuid.UUID, metrics []models.ExperimentMetricBind) (*models.Experiment, error)
	GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error)
	ListExperiments(ctx context.Context, flagKey *string, status *models.ExperimentStatus, limit, offset int32) ([]models.Experiment, error)
	UpdateExperimentStatus(ctx context.Context, id uuid.UUID, callerRole models.UserRole, callerID uuid.UUID, action models.Action, comment *string, result *models.ExperimentResult) (*models.Experiment, error)
	AddApprover(ctx context.Context, experimenterID, approverID uuid.UUID) error
	SetMinApprovalsRequired(ctx context.Context, id uuid.UUID, minApprovals int) error
	UpdateExperiment(ctx context.Context, id uuid.UUID, name *string, traffic *int16, targeting *string, variants *[]models.Variant, metrics *[]models.ExperimentMetricBind, callerId uuid.UUID, callerRole models.UserRole) (*models.Experiment, error)
	RemoveApprover(ctx context.Context, experimenterID, approverID uuid.UUID) error
	GetExperimentReport(ctx context.Context, experimentId uuid.UUID, from, to time.Time, callerId uuid.UUID, callerRole models.UserRole) (*models.ExperimentReport, error)
	GetExperimentVersions(ctx context.Context, expID uuid.UUID, limit, offset int32) ([]models.Experiment, error)
}

type Handler struct {
	service   service
	validator *validator.Validate
}

func New(service service) *Handler {
	return &Handler{service: service, validator: validator.New()}
}

func toV1Experiment(e *models.Experiment) *v1.Experiment {
	status := v1.ExperimentStatus(e.Status)
	traffic := int(e.Traffic)
	version := int(e.Version)
	id := types.UUID(e.ExperimentID)

	variants := make([]v1.Variant, len(e.Variants))
	for i, v := range e.Variants {
		variants[i] = toV1Variant(v)
	}

	exp := &v1.Experiment{
		Id:              &id,
		FlagKey:         &e.FlagKey,
		Name:            &e.Name,
		Status:          &status,
		Traffic:         &traffic,
		Version:         &version,
		Variants:        &variants,
		Comment:         e.Comment,
		WinnerVariantID: e.WinnerVariantID,
	}
	if e.Metrics != nil {
		v1Metrics := make([]v1.ExperimentMetric, len(*e.Metrics))
		for i, m := range *e.Metrics {
			v1Metrics[i] = v1.ExperimentMetric{
				Id:        m.ID,
				IsPrimary: m.IsPrimary,
			}
		}
		exp.Metrics = &v1Metrics
	}
	return exp
}

func toV1Variant(v models.Variant) v1.Variant {
	id := types.UUID(v.ID)
	val := inferFlagValue(v.Value)
	isControl := v.IsControl
	return v1.Variant{
		Id:        &id,
		Name:      v.Name,
		Weight:    int(v.Weight),
		IsControl: &isControl,
		Value:     val,
	}
}

func inferFlagValue(val string) v1.FlagValue {
	var fv v1.FlagValue
	if b, err := strconv.ParseBool(val); err == nil {
		_ = fv.FromFlagValue2(b)
		return fv
	}
	if f, err := strconv.ParseFloat(val, 32); err == nil {
		_ = fv.FromFlagValue1(float32(f))
		return fv
	}
	_ = fv.FromFlagValue0(val)
	return fv
}

func extractFlagValue(fv v1.FlagValue) string {
	if s, err := fv.AsFlagValue0(); err == nil {
		return s
	}
	if f, err := fv.AsFlagValue1(); err == nil {
		return fmt.Sprintf("%g", f)
	}
	if b, err := fv.AsFlagValue2(); err == nil {
		return strconv.FormatBool(b)
	}
	return ""
}
