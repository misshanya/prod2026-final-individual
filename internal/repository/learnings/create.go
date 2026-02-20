package learnings

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"
)

func (r *repo) Create(ctx context.Context, l models.Learning) error {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	return q.AddLearning(ctx, storage.AddLearningParams{
		ExperimentID:  l.ExperimentID,
		Hypothesis:    l.Hypothesis,
		PrimaryMetric: l.PrimaryMetric,
		ResultType:    l.ResultType,
		Comment:       l.Comment,
		Tags:          l.Tags,
	})
}
