package metrics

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

func toModelMetric(m storage.Metric) *models.Metric {
	model := &models.Metric{
		ID:        m.ID,
		Key:       m.Key,
		Name:      m.Name,
		Type:      m.Type,
		EventName: m.EventName,
	}
	if m.Description.Valid {
		model.Description = &m.Description.String
	}
	return model
}
