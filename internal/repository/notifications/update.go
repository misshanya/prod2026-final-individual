package notifications

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"

	"github.com/google/uuid"
)

func (r *repo) ChangeNotificationStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.q.UpdateNotificationStatus(ctx, storage.UpdateNotificationStatusParams{
		ID:     id,
		Status: status,
	})
}
