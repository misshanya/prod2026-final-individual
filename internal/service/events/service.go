package events

import (
	"context"
	"prod3-2026/internal/models"
)

type repo interface {
	SendExposureEvent(ctx context.Context, event models.ExposureEvent) error
	SendCustomEvent(ctx context.Context, event models.CustomEvent) error
	CreateNewType(ctx context.Context, t models.EventType) (*models.EventType, error)
	ListEventTypes(ctx context.Context, limit, offset int32) ([]*models.EventType, error)
	DeleteEventType(ctx context.Context, name string) error
}

type service struct {
	repo repo
}

func New(repo repo) *service {
	return &service{
		repo: repo,
	}
}
