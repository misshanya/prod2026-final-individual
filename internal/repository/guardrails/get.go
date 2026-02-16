package guardrails

import (
	"context"
	"prod3-2026/internal/models"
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
