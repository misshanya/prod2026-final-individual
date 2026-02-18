package events

import (
	"context"
	"prod3-2026/internal/jwt"
	"prod3-2026/internal/models"

	"github.com/go-playground/validator/v10"
)

type service interface {
	SendExposureEvent(ctx context.Context, event models.ExposureEvent) error
	SendCustomEvent(ctx context.Context, event models.CustomEvent) error
	CreateNewType(ctx context.Context, t models.EventType) (*models.EventType, error)
	ListEventTypes(ctx context.Context, limit, offset int32) ([]*models.EventType, error)
	DeleteEventType(ctx context.Context, name string) error
}

type Handler struct {
	service    service
	validator  *validator.Validate
	jwtManager *jwt.Manager
}

func New(service service, jwtManager *jwt.Manager) *Handler {
	return &Handler{
		service:    service,
		validator:  validator.New(),
		jwtManager: jwtManager,
	}
}
