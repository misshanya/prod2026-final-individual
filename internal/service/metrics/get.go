package metrics

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

func (s *service) Get(ctx context.Context, id uuid.UUID) (*models.Metric, error) {
	return s.repo.Get(ctx, id)
}

func (s *service) List(ctx context.Context, limit, offset int32) ([]*models.Metric, error) {
	return s.repo.List(ctx, limit, offset)
}
