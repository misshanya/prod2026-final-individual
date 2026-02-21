package flags

import (
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type repo struct {
	q *storage.Queries
}

func New(db *pgxpool.Pool) *repo {
	return &repo{
		q: storage.New(db),
	}
}

func toModelFlag(f storage.Flag) *models.Flag {
	return &models.Flag{
		ID:           f.ID,
		DefaultValue: f.DefaultValue,
		Datatype:     models.FlagDataType(f.Datatype),
	}
}
