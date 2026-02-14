package events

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

func toModelType(t storage.EventType) *models.EventType {
	modelType := &models.EventType{
		ID:        t.ID,
		Name:      t.Name,
		IsActive:  t.IsActive,
		CreatedAt: t.CreatedAt.Time,
	}
	if t.Description.Valid {
		modelType.Description = &t.Description.String
	}
	return modelType
}
