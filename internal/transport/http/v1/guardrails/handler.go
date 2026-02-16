package guardrails

import (
	"context"
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/go-playground/validator/v10"
)

type service interface {
	Create(ctx context.Context, gr models.GuardRail) (*models.GuardRail, error)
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
