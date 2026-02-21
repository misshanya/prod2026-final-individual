package users

import (
	"context"

	"github.com/google/uuid"
)

func (r *repo) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteUser(ctx, id)
}
