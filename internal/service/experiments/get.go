package experiments

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

func (s *service) GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error) {
	return s.repo.GetExperiment(ctx, id)
}

func (s *service) ListExperiments(ctx context.Context, flagKey *string, status *models.ExperimentStatus, limit, offset int32) ([]models.Experiment, error) {
	return s.repo.ListExperiments(ctx, flagKey, status, limit, offset)
}

func (s *service) GetExperimentVersions(ctx context.Context, expID uuid.UUID, limit, offset int32) ([]models.Experiment, error) {
	return s.repo.GetExperimentVersions(ctx, expID, limit, offset)
}
