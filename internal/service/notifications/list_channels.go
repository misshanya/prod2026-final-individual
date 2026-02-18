package notifications

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *Service) ListChannels(ctx context.Context, limit, offset int32) ([]*models.NotificationChannel, error) {
	return s.repo.ListChannels(ctx, limit, offset)
}
