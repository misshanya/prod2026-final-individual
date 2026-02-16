package guardrails

import (
	"context"
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type service interface {
	Create(ctx context.Context, gr models.GuardRail) (*models.GuardRail, error)
	ListGuardrailsByExperiment(ctx context.Context, expID uuid.UUID, limit, offset int32) ([]*models.GuardRail, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetGuardrailTriggerLogs(ctx context.Context, experimentId uuid.UUID, limit, offset int32) ([]*models.GuardRailTriggerLog, error)
}

type Handler struct {
	service   service
	validator *validator.Validate
}

func New(service service) *Handler {
	return &Handler{
		service:   service,
		validator: validator.New(),
	}
}

func toV1Guardrail(gr *models.GuardRail) *v1.Guardrail {
	return &v1.Guardrail{
		Id:            gr.ID,
		ExperimentId:  gr.ExperimentID,
		MetricId:      gr.MetricID,
		Threshold:     gr.Threshold,
		ThresholdType: v1.GuardrailThresholdType(gr.ThresholdType),
		WindowSeconds: gr.WindowSeconds,
		Action:        v1.GuardrailAction(gr.Action),
	}
}

func toV1GuardrailLog(log *models.GuardRailTriggerLog) *v1.GuardrailLog {
	return &v1.GuardrailLog{
		Id:             log.ID,
		ExperimentId:   log.ExperimentID,
		MetricValue:    log.MetricValue,
		ThresholdValue: log.ThresholdValue,
		TriggeredAt:    log.TriggeredAt,
	}
}
