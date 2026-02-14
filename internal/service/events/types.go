package events

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *service) CreateNewType(ctx context.Context, t models.EventType) (*models.EventType, error) {
	return s.repo.CreateNewType(ctx, t)
}

func (s *service) ListEventTypes(ctx context.Context, limit, offset int32) ([]*models.EventType, error) {
	return s.repo.ListEventTypes(ctx, limit, offset)
}

func (s *service) DeleteEventType(ctx context.Context, name string) error {
	return s.repo.DeleteEventType(ctx, name)
}
