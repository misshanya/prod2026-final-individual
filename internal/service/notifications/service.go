package notifications

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

type repo interface {
	Enqueue(ctx context.Context, notification models.Notification) error
	GetPending(ctx context.Context) ([]*models.Notification, error)
	ChangeNotificationStatus(ctx context.Context, id uuid.UUID, status string) error
	GetChannels(ctx context.Context) ([]*models.NotificationChannel, error)
}

type Service struct {
	repo     repo
	tgSender sender
}

func New(repo repo) *Service {
	return &Service{
		repo:     repo,
		tgSender: NewTelegramSender(),
	}
}
