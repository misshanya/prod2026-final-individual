package events

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *service) SendExposureEvent(ctx context.Context, event models.ExposureEvent) error {
	return s.repo.SendExposureEvent(ctx, event)
}
