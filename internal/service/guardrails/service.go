package guardrails

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

type repo interface {
	Create(ctx context.Context, gr models.GuardRail) (*models.GuardRail, error)
	ListGuardrailsByExperiment(ctx context.Context, expID uuid.UUID, limit, offset int32) ([]*models.GuardRail, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetGuardrailTriggerLogs(ctx context.Context, experimentId uuid.UUID, limit, offset int32) ([]*models.GuardRailTriggerLog, error)
}

type service struct {
	repo repo
}

func New(repo repo) *service {
	return &service{
		repo: repo,
	}
}
