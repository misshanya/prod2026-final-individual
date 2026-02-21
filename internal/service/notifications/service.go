package notifications

import (
	"context"
	"prod3-2026/internal/models"
	"sync"

	"github.com/google/uuid"
)

type repo interface {
	Enqueue(ctx context.Context, notification models.Notification, fingerprint string, throttlingSecs float64) error
	GetPending(ctx context.Context) ([]*models.Notification, error)
	ChangeNotificationStatus(ctx context.Context, id uuid.UUID, status string) error
	GetChannels(ctx context.Context) ([]*models.NotificationChannel, error)

	CreateChannel(ctx context.Context, channel models.NotificationChannel) (*models.NotificationChannel, error)
	ListChannels(ctx context.Context, limit, offset int32) ([]*models.NotificationChannel, error)
	DeleteChannel(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	repo repo

	tgSender    sender
	slackSender sender
	workerWg    sync.WaitGroup
}

func New(repo repo) *Service {
	return &Service{
		repo:        repo,
		tgSender:    NewTelegramSender(),
		slackSender: NewSlackSender(),
	}
}
