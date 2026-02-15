package metrics

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

type repo interface {
	Create(ctx context.Context, m models.Metric) (*models.Metric, error)
	Get(ctx context.Context, id uuid.UUID) (*models.Metric, error)
	List(ctx context.Context, limit, offset int32) ([]*models.Metric, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type service struct {
	repo repo
}

func New(repo repo) *service {
	return &service{
		repo: repo,
	}
}
