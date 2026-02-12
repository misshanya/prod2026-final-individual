package flags

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/go-playground/validator/v10"
)

type service interface {
	CreateFlag(ctx context.Context, id string, defaultValue string, datatype models.FlagDataType) (*models.Flag, error)
	GetFlag(ctx context.Context, id string) (*models.Flag, error)
	ListFlags(ctx context.Context, limit, offset int32) ([]*models.Flag, error)
	UpdateFlag(ctx context.Context, id string, defaultValue *string, datatype *models.FlagDataType) (*models.Flag, error)
	DeleteFlag(ctx context.Context, id string) error
}

type Handler struct {
	service   service
	validator *validator.Validate
}

func New(service service) *Handler {
	return &Handler{service: service, validator: validator.New()}
}
