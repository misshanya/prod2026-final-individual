package flags

import (
	"context"
	"prod3-2026/internal/errorz"
)

func (r *repo) DeleteFlag(ctx context.Context, id string) error {
	rows, err := r.q.DeleteFlag(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errorz.ErrFlagNotFound
	}
	return nil
}
