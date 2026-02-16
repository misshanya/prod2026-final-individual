package guardrails

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

func (s *service) GetGuardrailTriggerLogs(ctx context.Context, experimentId uuid.UUID, limit, offset int32) ([]*models.GuardRailTriggerLog, error) {
	return s.repo.GetGuardrailTriggerLogs(ctx, experimentId, limit, offset)
}
