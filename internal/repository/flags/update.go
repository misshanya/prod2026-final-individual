package flags

import (
	"context"
	"errors"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *repo) UpdateFlag(ctx context.Context, id string, defaultValue *string, datatype *models.FlagDataType) (*models.Flag, error) {
	arg := storage.UpdateFlagParams{
		ID: id,
	}

	if defaultValue != nil {
		arg.DefaultValue = pgtype.Text{String: *defaultValue, Valid: true}
	}

	if datatype != nil {
		arg.Datatype = pgtype.Text{String: string(*datatype), Valid: true}
	}

	f, err := r.q.UpdateFlag(ctx, arg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrFlagNotFound
		}
		return nil, err
	}
	return toModelFlag(f), nil
}

func (r *repo) UpdateDefaultValue(ctx context.Context, id string, defaultValue string) error {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	err := q.UpdateDefaultValue(ctx, storage.UpdateDefaultValueParams{
		ID:           id,
		DefaultValue: defaultValue,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errorz.ErrFlagNotFound
		}
		return err
	}
	return nil
}
