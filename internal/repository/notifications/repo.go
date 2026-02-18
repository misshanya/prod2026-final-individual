package notifications

import (
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type repo struct {
	db *pgxpool.Pool
	q  *storage.Queries
}

func New(db *pgxpool.Pool) *repo {
	return &repo{
		db: db,
		q:  storage.New(db),
	}
}

func toModelNotification(n storage.NotificationQueue) (*models.Notification, error) {
	return &models.Notification{
		ID:        n.ID,
		EventType: n.EventType,
		Payload:   n.Payload,
		Status:    n.Status,
		CreatedAt: n.CreatedAt.Time,
	}, nil
}

func toModelNotificationChannel(n storage.NotificationChannel) *models.NotificationChannel {
	return &models.NotificationChannel{
		ID:        n.ID,
		Name:      n.Name,
		Type:      n.Type,
		EventType: n.EventType,
		Config:    n.Config,
		Enabled:   n.IsEnabled,
	}
}
