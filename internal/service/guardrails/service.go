package guardrails

import (
	"context"
	"prod3-2026/internal/models"
)

type repo interface {
	Create(ctx context.Context, gr models.GuardRail) (*models.GuardRail, error)
}

type service struct {
	repo repo
}

func New(repo repo) *service {
	return &service{
		repo: repo,
	}
}
