package metrics

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *service) Create(ctx context.Context, m models.Metric) (*models.Metric, error) {
	return s.repo.Create(ctx, m)
}
