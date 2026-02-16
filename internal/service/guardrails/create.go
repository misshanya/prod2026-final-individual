package guardrails

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *service) Create(ctx context.Context, gr models.GuardRail) (*models.GuardRail, error) {
	return s.repo.Create(ctx, gr)
}
