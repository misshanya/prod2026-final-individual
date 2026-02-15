package experiments

import (
	"context"

	"github.com/google/uuid"
)

func (s *service) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteExperiment(ctx, id)
}
