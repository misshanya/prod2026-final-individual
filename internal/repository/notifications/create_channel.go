package notifications

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"
)

func (r *repo) CreateChannel(ctx context.Context, channel models.NotificationChannel) (*models.NotificationChannel, error) {
	chDb, err := r.q.CreateNotificationChannel(ctx, storage.CreateNotificationChannelParams{
		Name:      channel.Name,
		Type:      channel.Type,
		EventType: channel.EventType,
		Config:    channel.Config,
		IsEnabled: channel.Enabled,
	})
	if err != nil {
		return nil, err
	}
	return toModelNotificationChannel(chDb), nil
}
