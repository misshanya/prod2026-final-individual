package flags

import (
	"context"
	"errors"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *repo) GetFlag(ctx context.Context, id string) (*models.Flag, error) {
	f, err := r.q.GetFlag(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrFlagNotFound
		}
		return nil, err
	}
	return toModelFlag(f), nil
}

func (r *repo) ListFlags(ctx context.Context, limit, offset int32) ([]*models.Flag, error) {
	arg := storage.ListFlagsParams{
		Limit:  limit,
		Offset: offset,
	}
	flags, err := r.q.ListFlags(ctx, arg)
	if err != nil {
		return nil, err
	}

	modelFlags := make([]*models.Flag, len(flags))
	for i, f := range flags {
		modelFlags[i] = toModelFlag(f)
	}
	return modelFlags, nil
}
