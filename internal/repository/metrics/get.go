package metrics

import (
	"context"
	"database/sql"
	"errors"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

func (r *repo) Get(ctx context.Context, id uuid.UUID) (*models.Metric, error) {
	m, err := r.q.GetMetric(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errorz.ErrMetricNotFound
		}
		return nil, err
	}
	return toModelMetric(m), nil
}

func (r *repo) List(ctx context.Context, limit, offset int32) ([]*models.Metric, error) {
	arg := storage.ListMetricsParams{
		Limit:  limit,
		Offset: offset,
	}
	metricsDb, err := r.q.ListMetrics(ctx, arg)
	if err != nil {
		return nil, err
	}
	metrics := make([]*models.Metric, len(metricsDb))
	for i, m := range metricsDb {
		metrics[i] = toModelMetric(m)
	}
	return metrics, nil
}
