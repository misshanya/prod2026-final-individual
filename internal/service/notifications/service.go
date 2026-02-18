package notifications

import (
	"context"
	"prod3-2026/internal/models"
)

type repo interface {
	Enqueue(ctx context.Context, notification models.Notification) error
}

type service struct {
	repo repo
}

func New(repo repo) *service {
	return &service{
		repo: repo,
	}
}
