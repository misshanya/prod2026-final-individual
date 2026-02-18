package notifications

import (
	"context"

	"github.com/google/uuid"
)

func (r *repo) DeleteChannel(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteNotificationChannel(ctx, id)
}
