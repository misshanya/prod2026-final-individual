package users

import (
	"context"
	"errors"
	"prod3-2026/internal/errorz"
	"prod3-2026/pkg/dberrors"

	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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

func (r *repo) GetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
	u, err := r.q.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrUserNotFound
		}
		return nil, err
	}
	return toModelUser(u)
}

func (r *repo) GetExperimenter(ctx context.Context, id uuid.UUID) (*models.UserWithSettings, error) {
	u, err := r.q.GetUserProfileWithSettings(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrUserNotFound
		}
		return nil, err
	}

	return &models.UserWithSettings{
		User: &models.User{
			ID:        u.ID,
			Email:     u.Email,
			Role:      models.UserRole(u.Role),
			CreatedAt: u.CreatedAt.Time,
			UpdatedAt: u.UpdatedAt.Time,
		},
		Settings: &models.ApprovalConfig{
			UserID:       u.ID,
			MinApprovals: int(u.MinApprovals),
			Approvers:    u.ApproverIds,
		},
	}, nil
}

func (r *repo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	u, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrUserNotFound
		}
		return nil, err
	}
	return toModelUser(u)
}

func (r *repo) ListUsers(ctx context.Context, limit, offset int32) ([]*models.User, error) {
	arg := storage.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	}
	users, err := r.q.ListUsers(ctx, arg)
	if err != nil {
		return nil, err
	}

	modelUsers := make([]*models.User, len(users))
	for i, u := range users {
		mu, err := toModelUser(u)
		if err != nil {
			return nil, err
		}
		modelUsers[i] = mu
	}
	return modelUsers, nil
}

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

func (r *repo) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteUser(ctx, id)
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
