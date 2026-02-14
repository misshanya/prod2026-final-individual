package events

import (
	"context"
	"prod3-2026/internal/models"
)

type repo interface {
	SendExposureEvent(ctx context.Context, event models.ExposureEvent) error
}

type service struct {
	repo repo
}

func New(repo repo) *service {
	return &service{
		repo: repo,
	}
}
