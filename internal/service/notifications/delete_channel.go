package notifications

import (
	"context"

	"github.com/google/uuid"
)

func (s *Service) DeleteChannel(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteChannel(ctx, id)
}
