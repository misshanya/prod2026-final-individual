package events

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *service) SendCustomEvent(ctx context.Context, event models.CustomEvent) error {
	return s.repo.SendCustomEvent(ctx, event)
}
