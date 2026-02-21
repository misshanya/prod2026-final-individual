package experiments

import (
	"context"
	"errors"
	"log/slog"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repo) GetMetricsDefs(ctx context.Context, expID uuid.UUID) ([]models.MetricDef, error) {
	rows, err := r.q.GetMetricsForExperiment(ctx, expID)
	if err != nil {
		return nil, err
	}

	metrics := make([]models.MetricDef, len(rows))
	for i, row := range rows {
		metrics[i] = models.MetricDef{
			ID:        row.ID,
			Key:       row.Key,
			Name:      row.Name,
			EventName: row.EventName,
			Type:      row.Type,
			IsPrimary: row.IsPrimary,
		}
	}

	return metrics, nil
}

func (r *Repo) GetVariantStats(ctx context.Context, expID uuid.UUID, metricName string, from, to time.Time) ([]models.VariantStat, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			slog.Error("failed to rollback transaction", "error", err)
		}
	}()

	qtx := r.q.WithTx(tx)

	realExp, err := qtx.GetLatestExperimentVersion(ctx, expID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentNotFound
		}
		return nil, err
	}

	rows, err := qtx.GetExperimentReport(ctx, storage.GetExperimentReportParams{
		ExperimentID: realExp.ID,
		TargetEvent:  metricName,
		FromTs:       pgtype.Timestamptz{Valid: true, Time: from},
		ToTs:         pgtype.Timestamptz{Valid: true, Time: to},
	})
	if err != nil {
		return nil, err
	}

	stats := make([]models.VariantStat, len(rows))
	for i, row := range rows {
		stats[i] = models.VariantStat{
			VariantID:   row.VariantID,
			VariantName: row.VariantName,
			IsControl:   row.IsControl,
			Impressions: row.Impressions,
			Conversions: row.Conversions,
			TotalValue:  row.TotalValue,
		}
	}

	return stats, err
}
