package notifications

import (
	"context"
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
