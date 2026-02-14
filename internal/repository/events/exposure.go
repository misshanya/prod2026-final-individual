package events

import (
	"context"
	"encoding/json"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
)

func (r *repo) SendExposureEvent(ctx context.Context, event models.ExposureEvent) error {
	params := storage.SendExposureEventParams{
		DecisionID: event.DecisionID,
		SubjectKey: event.SubjectKey,
	}

	if event.Metadata != nil {
		metadata, _ := json.Marshal(event.Metadata)
		params.Metadata = metadata
	}

	if event.ExperimentID != nil {
		params.ExperimentID = pgtype.UUID{Bytes: *event.ExperimentID, Valid: true}
	}
	if event.VariantID != nil {
		params.VariantID = pgtype.UUID{Bytes: *event.VariantID, Valid: true}
	}

	// тут не нужна никакая обработка бизнесовых ошибок, событие просто пишется
	return r.q.SendExposureEvent(ctx, params)
}
