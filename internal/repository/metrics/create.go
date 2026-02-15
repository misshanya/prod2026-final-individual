package metrics

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/dberrors"

	"github.com/jackc/pgx/v5/pgtype"
)

func (r *repo) Create(ctx context.Context, metric models.Metric) (*models.Metric, error) {
	arg := storage.CretaeMetricParams{
		Key:       metric.Key,
		Name:      metric.Name,
		EventName: metric.EventName,
		Type:      metric.Type,
	}
	if metric.Description != nil {
		arg.Description = pgtype.Text{Valid: true, String: *metric.Description}
	}
	m, err := r.q.CretaeMetric(ctx, arg)
	if err != nil {
		if dberrors.IsUniqueViolation(err) {
			return nil, errorz.ErrMetricAlreadyExists
		}
		return nil, err
	}
	return toModelMetric(m), nil
}
