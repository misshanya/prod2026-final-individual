package guardrails

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"
)

func (r *repo) LogGuardrailTrigger(ctx context.Context, log models.GuardRailTriggerLog) error {
	return r.q.LogGuardrailTrigger(ctx, storage.LogGuardrailTriggerParams{
		GuardrailID:    log.GuardRailID,
		ExperimentID:   log.ExperimentID,
		MetricValue:    log.MetricValue,
		ThresholdValue: log.ThresholdValue,
	})
}
