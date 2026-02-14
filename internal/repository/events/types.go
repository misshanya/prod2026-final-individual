package events

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/dberrors"

	"github.com/jackc/pgx/v5/pgtype"
)

func (r *repo) CreateNewType(ctx context.Context, t models.EventType) (*models.EventType, error) {
	params := storage.CreateCustomEventTypeParams{
		Name: t.Name,
	}
	if t.Description != nil {
		params.Description = pgtype.Text{Valid: true, String: *t.Description}
	}

	tDb, err := r.q.CreateCustomEventType(ctx, params)
	if err != nil {
		if dberrors.IsUniqueViolation(err) {
			return nil, errorz.ErrEventTypeAlreadyExists
		}
		return nil, err
	}

	return toModelType(tDb), nil
}

func (r *repo) ListEventTypes(ctx context.Context, limit, offset int32) ([]*models.EventType, error) {
	typesDb, err := r.q.ListCustomEventTypes(ctx, storage.ListCustomEventTypesParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}

	types := make([]*models.EventType, len(typesDb))
	for i, t := range typesDb {
		types[i] = toModelType(t)
	}

	return types, nil
}

func (r *repo) DeleteEventType(ctx context.Context, name string) error {
	return r.q.DeleteEventType(ctx, name)
}
