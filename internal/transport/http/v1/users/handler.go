package users

import (
	"context"
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
)

type service interface {
	CreateUser(ctx context.Context, email, password string, role models.UserRole) (*models.User, error)
	Login(ctx context.Context, email string, password string) (*models.User, string, error)
	GetUser(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	ListUsers(ctx context.Context, limit, offset int32) ([]*models.User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, email, password *string, role *models.UserRole, requesterRole models.UserRole) (*models.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetExperimenter(ctx context.Context, id uuid.UUID) (*models.UserWithSettings, error)
}

type Handler struct {
	service   service
	validator *validator.Validate
}

func New(service service) *Handler {
	return &Handler{service: service, validator: validator.New()}
}

func toV1User(u *models.User) *v1.User {
	email := openapitypes.Email(u.Email)
	id := u.ID
	role := v1.UserRole(u.Role)
	return &v1.User{
		Email: &email,
		Id:    &id,
		Role:  &role,
	}
}
