package guardrails

import (
	"context"
	"errors"
	"log/slog"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *repo) GetActiveGuardrails(ctx context.Context) ([]*models.GuardRailForWorker, error) {
	rulesDb, err := r.q.GetActiveGuardrails(ctx)
	if err != nil {
		return nil, err
	}

	rules := make([]*models.GuardRailForWorker, len(rulesDb))
	for i, ruleDb := range rulesDb {
		rules[i] = &models.GuardRailForWorker{
			GuardRail: models.GuardRail{
				ID:            ruleDb.GuardrailID,
				ExperimentID:  ruleDb.ExperimentID,
				Threshold:     ruleDb.Threshold,
				ThresholdType: ruleDb.ThresholdType,
				WindowSeconds: ruleDb.WindowSeconds,
				Action:        ruleDb.Action,
			},
			EventName:  ruleDb.EventName,
			MetricType: ruleDb.MetricType,
		}
	}

	return rules, nil
}

func (r *repo) ListGuardrailsByExperiment(ctx context.Context, expID uuid.UUID, limit, offset int32) ([]*models.GuardRail, error) {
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

	_, err = qtx.GetLatestExperimentVersion(ctx, expID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentNotFound
		}
		return nil, err
	}

	rulesDb, err := qtx.ListGuardrailsByExperimentID(ctx, storage.ListGuardrailsByExperimentIDParams{
		ExperimentID: expID,
		Limit:        limit,
		Offset:       offset,
	})
	if err != nil {
		return nil, err
	}

	rules := make([]*models.GuardRail, len(rulesDb))
	for i, ruleDb := range rulesDb {
		rules[i] = &models.GuardRail{
			ID:            ruleDb.ID,
			ExperimentID:  ruleDb.ExperimentID,
			Threshold:     ruleDb.Threshold,
			ThresholdType: ruleDb.ThresholdType,
			WindowSeconds: ruleDb.WindowSeconds,
			Action:        ruleDb.Action,
			MetricID:      ruleDb.MetricID,
		}
	}

	return rules, nil
}
