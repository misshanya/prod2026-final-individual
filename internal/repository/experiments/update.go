package experiments

import (
	"context"
	"errors"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repo) UpdateExperimentStatus(ctx context.Context, id uuid.UUID, status models.ExperimentStatus) (*models.Experiment, error) {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}

	exp, err := q.UpdateExperimentStatus(ctx, storage.UpdateExperimentStatusParams{
		ID:     id,
		Status: string(status),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentNotFound
		}
		return nil, err
	}

	variants, err := q.GetExperimentVariants(ctx, exp.ID)
	if err != nil {
		return nil, err
	}

	return toModelExperiment(exp, toModelVariants(variants)), nil
}

func (r *Repo) FinishExperiment(ctx context.Context, id uuid.UUID, res models.ExperimentResult, comment string) (*models.Experiment, error) {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}

	var winnerID pgtype.UUID
	if res.WinnerVariantID != nil {
		winnerID = pgtype.UUID{Bytes: *res.WinnerVariantID, Valid: true}
	}

	row, err := q.FinishExperiment(ctx, storage.FinishExperimentParams{
		ID:              id,
		ResultType:      pgtype.Text{String: res.Type, Valid: true},
		WinnerVariantID: winnerID,
		ResultComment:   pgtype.Text{String: comment, Valid: true},
	})

	if err != nil {
		return nil, err
	}

	variants, err := q.GetExperimentVariants(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	return toModelExperiment(row, toModelVariants(variants)), nil
}
