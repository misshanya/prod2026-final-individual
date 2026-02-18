package notifications

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"
)

func (r *repo) Enqueue(ctx context.Context, n models.Notification, fingerprint string, throttlingSecs float64) error {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	return q.EnqueueNotification(ctx, storage.EnqueueNotificationParams{
		EventType:   n.EventType,
		Payload:     n.Payload,
		Fingerprint: fingerprint,
		Secs:        throttlingSecs,
	})
}
