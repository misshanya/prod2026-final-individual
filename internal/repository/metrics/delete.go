package metrics

import (
	"context"

	"github.com/google/uuid"
)

func (r *repo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteMetric(ctx, id)
}
