package notifications

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"
)

func (r *repo) GetPending(ctx context.Context) ([]*models.Notification, error) {
	notificationsDb, err := r.q.GetPendingNotifications(ctx)
	if err != nil {
		return nil, err
	}

	notifications := make([]*models.Notification, len(notificationsDb))
	for i, n := range notificationsDb {
		model, err := toModelNotification(n)
		if err != nil {
			return nil, err
		}
		notifications[i] = model
	}

	return notifications, nil
}

// Служебный метод для получения каналов для отправки

func (r *repo) GetChannels(ctx context.Context) ([]*models.NotificationChannel, error) {
	channelsDb, err := r.q.GetAllNotificationChannels(ctx)
	if err != nil {
		return nil, err
	}

	channels := make([]*models.NotificationChannel, len(channelsDb))
	for i, c := range channelsDb {
		channels[i] = toModelNotificationChannel(c)
	}

	return channels, nil
}

// Метод для получения каналов для админки. Отличие от метода выше - пагинация

func (r *repo) ListChannels(ctx context.Context, limit, offset int32) ([]*models.NotificationChannel, error) {
	channelsDb, err := r.q.ListNotificationChannels(ctx, storage.ListNotificationChannelsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	channels := make([]*models.NotificationChannel, len(channelsDb))
	for i, c := range channelsDb {
		channels[i] = toModelNotificationChannel(c)
	}

	return channels, nil
}
