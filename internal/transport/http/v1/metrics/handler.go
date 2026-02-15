package metrics

import (
	"context"
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type service interface {
	Create(ctx context.Context, m models.Metric) (*models.Metric, error)
	Get(ctx context.Context, id uuid.UUID) (*models.Metric, error)
	List(ctx context.Context, limit, offset int32) ([]*models.Metric, error)
	Delete(ctx context.Context, id uuid.UUID) error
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

func toV1Metric(m *models.Metric) *v1.Metric {
	return &v1.Metric{
		Id:          m.ID,
		Name:        m.Name,
		Key:         m.Key,
		Type:        v1.MetricType(m.Type),
		EventName:   m.EventName,
		Description: m.Description,
	}
}
