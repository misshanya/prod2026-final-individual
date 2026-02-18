package notifications

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *service) Enqueue(ctx context.Context, notification models.Notification) error {
	return s.repo.Enqueue(ctx, notification)
}
