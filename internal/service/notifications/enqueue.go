package notifications

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *Service) Enqueue(ctx context.Context, notification models.Notification, fingerprint string, throttlingSecs float64) error {
	return s.repo.Enqueue(ctx, notification, fingerprint, throttlingSecs)
}
