package events

import (
	"context"
	"encoding/json"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/dberrors"
)

func (r *repo) SendCustomEvent(ctx context.Context, event models.CustomEvent) error {
	params := storage.SendCustomEventParams{
		ID:         event.ID,
		EventName:  event.EventName,
		DecisionID: event.DecisionID,
		SubjectKey: event.SubjectKey,
	}

	if event.Metadata != nil {
		metadata, _ := json.Marshal(event.Metadata)
		params.Metadata = metadata
	}

	err := r.q.SendCustomEvent(ctx, params)
	if err != nil {
		if dberrors.IsForeignKeyViolation(err) {
			return errorz.ErrUnknownEventType // нет такого event name в таблице event_types
		}
		return err
	}
	return nil
}
