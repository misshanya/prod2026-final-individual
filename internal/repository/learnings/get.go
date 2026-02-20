package learnings

import (
	"context"
	"errors"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *repo) GetByExperiment(ctx context.Context, expID uuid.UUID) (*models.Learning, error) {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	learningDb, err := q.GetLearning(ctx, expID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrLearningNotFound
		}
		return nil, err
	}
	return toModelLearning(learningDb), nil
}

func (r *repo) Search(ctx context.Context, query *string, tags []string, limit, offset int32) ([]*models.LearningSummary, error) {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	params := storage.SearchLearningsParams{
		Tags:   tags,
		Limit:  limit,
		Offset: offset,
	}
	if query != nil {
		params.Query = pgtype.Text{Valid: true, String: *query}
	}
	rows, err := q.SearchLearnings(ctx, params)
	if err != nil {
		return nil, err
	}

	result := make([]*models.LearningSummary, len(rows))
	for i, row := range rows {
		result[i] = &models.LearningSummary{
			ExperimentID:   row.ExperimentID,
			ExperimentName: row.ExperimentName,
			FlagKey:        row.FlagKey,
			Hypothesis:     row.Hypothesis,
			ResultType:     row.ResultType,
			Comment:        row.Comment,
			Tags:           row.Tags,
			CreatedAt:      row.CreatedAt.Time,
		}
	}

	return result, nil
}

func (r *repo) GetSimilar(ctx context.Context, flagKey string, tags []string) ([]*models.SimilarLearning, error) {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	rows, err := q.FindSimilarExperiments(ctx, storage.FindSimilarExperimentsParams{
		FlagKey: flagKey,
		Tags:    tags,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*models.SimilarLearning, len(rows))
	for i, row := range rows {
		result[i] = &models.SimilarLearning{
			ExperimentID:   row.ExperimentID,
			ExperimentName: row.Name,
			ResultType:     row.ResultType,
			Hypothesis:     row.Hypothesis,
		}
	}

	return result, nil
}
