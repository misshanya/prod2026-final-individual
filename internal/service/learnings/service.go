package learnings

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

type repo interface {
	Create(ctx context.Context, l models.Learning) error
	GetByExperiment(ctx context.Context, expID uuid.UUID) (*models.Learning, error)
	Search(ctx context.Context, query *string, tags []string, limit, offset int32) ([]*models.LearningSummary, error)
	GetSimilar(ctx context.Context, flagKey string, tags []string) ([]*models.SimilarLearning, error)
}

type service struct {
	repo repo
}

func New(repo repo) *service {
	return &service{
		repo: repo,
	}
}
