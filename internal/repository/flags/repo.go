package flags

import (
	"context"
	"errors"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"
	"prod3-2026/pkg/dberrors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repo struct {
	q *storage.Queries
}

func New(db *pgxpool.Pool) *repo {
	return &repo{
		q: storage.New(db),
	}
}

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

func toModelFlag(f storage.Flag) *models.Flag {
	return &models.Flag{
		ID:           f.ID,
		DefaultValue: f.DefaultValue,
		Datatype:     models.FlagDataType(f.Datatype),
	}
}
