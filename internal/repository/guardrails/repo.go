package guardrails

import (
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type repo struct {
	db *pgxpool.Pool
	q  *storage.Queries
}

func New(db *pgxpool.Pool) *repo {
	return &repo{
		db: db,
		q:  storage.New(db),
	}
}

func toModelGuardrail(g storage.Guardrail) *models.GuardRail {
	return &models.GuardRail{
		ID:            g.ID,
		ExperimentID:  g.ExperimentID,
		MetricID:      g.MetricID,
		Threshold:     g.Threshold,
		ThresholdType: g.ThresholdType,
		WindowSeconds: g.WindowSeconds,
		Action:        g.Action,
	}
}
