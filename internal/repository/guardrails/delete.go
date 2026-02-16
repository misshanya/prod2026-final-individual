package guardrails

import (
	"context"

	"github.com/google/uuid"
)

func (r *repo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteGuardrail(ctx, id)
}
