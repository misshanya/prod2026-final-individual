package users

import (
	"context"
	"errors"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/dberrors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *repo) UpdateUser(ctx context.Context, id uuid.UUID, email, password *string, role *models.UserRole) (*models.User, error) {
	arg := storage.UpdateUserParams{
		ID: id,
	}

	if email != nil {
		arg.Email = pgtype.Text{String: *email, Valid: true}
	}

	if password != nil {
		arg.Password = pgtype.Text{String: *password, Valid: true}
	}

	if role != nil {
		arg.Role = pgtype.Text{String: string(*role), Valid: true}
	}

	u, err := r.q.UpdateUser(ctx, arg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrUserNotFound
		}
		if dberrors.IsUniqueViolation(err) {
			return nil, errorz.ErrUserAlreadyExists
		}
		return nil, err
	}
	return toModelUser(u)
}
