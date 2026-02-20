package learnings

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

func toModelLearning(dbLearning storage.ExperimentLearning) *models.Learning {
	return &models.Learning{
		ExperimentID:  dbLearning.ExperimentID,
		Hypothesis:    dbLearning.Hypothesis,
		PrimaryMetric: dbLearning.PrimaryMetric,
		ResultType:    dbLearning.ResultType,
		Comment:       dbLearning.Comment,
		Tags:          dbLearning.Tags,
		CreatedAt:     dbLearning.CreatedAt.Time,
	}
}
