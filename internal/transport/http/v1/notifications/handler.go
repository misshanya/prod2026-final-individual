package notifications

import (
	"context"
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type service interface {
	CreateChannel(ctx context.Context, channel models.NotificationChannel) (*models.NotificationChannel, error)
	ListChannels(ctx context.Context, limit, offset int32) ([]*models.NotificationChannel, error)
	DeleteChannel(ctx context.Context, id uuid.UUID) error
}

type Handler struct {
	service   service
	validator *validator.Validate
}

func New(service service) *Handler {
	return &Handler{service: service, validator: validator.New()}
}

func toV1NotificationChannel(channel *models.NotificationChannel) *v1.NotificationChannel {
	return &v1.NotificationChannel{
		Id:        channel.ID,
		Name:      channel.Name,
		Type:      v1.NotificationChannelType(channel.Type),
		EventType: v1.NotificationChannelEventType(channel.EventType),
		Config:    channel.Config,
		IsEnabled: channel.Enabled,
	}
}
