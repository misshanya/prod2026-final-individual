package learnings

import (
	"context"
	"prod3-2026/internal/models"
)

func (s *service) Create(ctx context.Context, l models.Learning) error {
	return s.repo.Create(ctx, l)
}
