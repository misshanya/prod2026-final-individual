package experiments

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repo) LogExperimentAction(ctx context.Context, experimentID uuid.UUID, userID uuid.UUID, action string, comment *string) error {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	params := storage.LogExperimentActionParams{
		ExperimentID: experimentID,
		UserID:       userID,
		Action:       action,
	}
	if comment != nil {
		params.Comment = pgtype.Text{String: *comment, Valid: true}
	}
	return q.LogExperimentAction(ctx, params)
}
