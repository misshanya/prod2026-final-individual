package guardrails

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

func (s *service) ListGuardrailsByExperiment(ctx context.Context, expID uuid.UUID, limit, offset int32) ([]*models.GuardRail, error) {
	return s.repo.ListGuardrailsByExperiment(ctx, expID, limit, offset)
}
