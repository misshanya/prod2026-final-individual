package notifications

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *Service) CreateChannel(ctx context.Context, channel models.NotificationChannel) (*models.NotificationChannel, error) {
	return s.repo.CreateChannel(ctx, channel)
}
