package users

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

func toModelUser(u storage.User) (*models.User, error) {
	return &models.User{
		ID:        u.ID,
		Email:     u.Email,
		Password:  u.Password,
		Role:      models.UserRole(u.Role),
		CreatedAt: u.CreatedAt.Time,
		UpdatedAt: u.UpdatedAt.Time,
	}, nil
}
