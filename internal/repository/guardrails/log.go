package guardrails

import (
	"context"
	"errors"
	"log/slog"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *repo) LogGuardrailTrigger(ctx context.Context, log models.GuardRailTriggerLog) error {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	return q.LogGuardrailTrigger(ctx, storage.LogGuardrailTriggerParams{
		GuardrailID:    log.GuardRailID,
		ExperimentID:   log.ExperimentID,
		MetricValue:    log.MetricValue,
		ThresholdValue: log.ThresholdValue,
	})
}

func (r *repo) GetGuardrailTriggerLogs(ctx context.Context, experimentId uuid.UUID, limit, offset int32) ([]*models.GuardRailTriggerLog, error) {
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
	_, err = qtx.GetLatestExperimentVersion(ctx, experimentId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentNotFound
		}
		return nil, err
	}

	logsDb, err := qtx.GetGuardrailLogs(ctx, storage.GetGuardrailLogsParams{
		ExperimentID: experimentId,
		Limit:        limit,
		Offset:       offset,
	})
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	logs := make([]*models.GuardRailTriggerLog, len(logsDb))
	for i, logDb := range logsDb {
		logs[i] = &models.GuardRailTriggerLog{
			ID:             logDb.ID,
			GuardRailID:    logDb.GuardrailID,
			ExperimentID:   logDb.ExperimentID,
			MetricValue:    logDb.MetricValue,
			ThresholdValue: logDb.ThresholdValue,
			TriggeredAt:    logDb.TriggeredAt.Time,
		}
	}

	return logs, nil
}
