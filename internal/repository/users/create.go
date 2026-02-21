package users

import (
	"context"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/dberrors"
)

func (r *repo) CreateUser(ctx context.Context, email, password string, role models.UserRole) (*models.User, error) {
	arg := storage.CreateUserParams{
		Email:    email,
		Password: password,
		Role:     string(role),
	}
	u, err := r.q.CreateUser(ctx, arg)
	if err != nil {
		if dberrors.IsUniqueViolation(err) {
			return nil, errorz.ErrUserAlreadyExists
		}
		return nil, err
	}
	return toModelUser(u)
}
