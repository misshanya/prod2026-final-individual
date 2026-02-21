package flags

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/dberrors"
)

func (r *repo) CreateFlag(ctx context.Context, id string, defaultValue string, datatype models.FlagDataType) (*models.Flag, error) {
	arg := storage.CreateFlagParams{
		ID:           id,
		DefaultValue: defaultValue,
		Datatype:     string(datatype),
	}
	f, err := r.q.CreateFlag(ctx, arg)
	if err != nil {
		if dberrors.IsUniqueViolation(err) {
			return nil, errorz.ErrFlagAlreadyExists
		}
		return nil, err
	}
	return toModelFlag(f), nil
}
