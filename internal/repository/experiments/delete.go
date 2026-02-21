package experiments

import (
	"context"
	"prod3-2026/internal/errorz"

	"github.com/google/uuid"
)

func (r *Repo) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	rows, err := r.q.DeleteExperiment(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errorz.ErrExperimentNotFound
	}
	return nil
}
