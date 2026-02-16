package events

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *repo) SendExposureEvent(ctx context.Context, event models.ExposureEvent) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			slog.Default().Error("failed to rollback transaction", "error", err)
		}
	}()

	qtx := r.q.WithTx(tx)

	params := storage.SendExposureEventParams{
		DecisionID: event.DecisionID,
		SubjectKey: event.SubjectKey,
	}

	if event.Metadata != nil {
		metadata, _ := json.Marshal(event.Metadata)
		params.Metadata = metadata
	}

	if event.ExperimentID != nil {
		_, err := qtx.GetLatestExperimentVersion(ctx, *event.ExperimentID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errorz.ErrExperimentNotFound
			}
			return err
		}
		params.ExperimentID = pgtype.UUID{Bytes: *event.ExperimentID, Valid: true}
	}
	if event.VariantID != nil {
		_, err := qtx.GetVariant(ctx, *event.VariantID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errorz.ErrExperimentVariantNotFound
			}
			return err
		}
		params.VariantID = pgtype.UUID{Bytes: *event.VariantID, Valid: true}
	}

	err = qtx.SendExposureEvent(ctx, params)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}
