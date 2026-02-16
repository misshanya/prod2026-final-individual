package guardrails

import (
	"context"
	"errors"
	"log/slog"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/dberrors"

	"github.com/jackc/pgx/v5"
)

func (r *repo) Create(ctx context.Context, gr models.GuardRail) (*models.GuardRail, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			slog.Default().Error("failed to rollback transaction", "error", err)
		}
	}()

	qtx := r.q.WithTx(tx)

	if _, err := qtx.GetLatestExperimentVersion(ctx, gr.ExperimentID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentNotFound
		}
	}

	grDb, err := qtx.CreateGuardrail(ctx, storage.CreateGuardrailParams{
		ExperimentID:  gr.ExperimentID,
		MetricID:      gr.MetricID,
		Threshold:     gr.Threshold,
		ThresholdType: gr.ThresholdType,
		WindowSeconds: gr.WindowSeconds,
		Action:        gr.Action,
	})
	if err != nil {
		if dberrors.IsForeignKeyViolation(err) {
			return nil, errorz.ErrMetricNotFound
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return toModelGuardrail(grDb), nil
}
