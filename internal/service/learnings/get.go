package learnings

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

func (s *service) GetByExperiment(ctx context.Context, expID uuid.UUID) (*models.Learning, error) {
	return s.repo.GetByExperiment(ctx, expID)
}

func (s *service) Search(ctx context.Context, query *string, tags []string, limit, offset int32) ([]*models.LearningSummary, error) {
	return s.repo.Search(ctx, query, tags, limit, offset)
}

func (s *service) GetSimilar(ctx context.Context, flagKey string, tags []string) ([]*models.SimilarLearning, error) {
	return s.repo.GetSimilar(ctx, flagKey, tags)
}
