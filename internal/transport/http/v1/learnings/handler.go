package learnings

import (
	"context"
	"prod3-2026/internal/models"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type service interface {
	GetByExperiment(ctx context.Context, expID uuid.UUID) (*models.Learning, error)
	Search(ctx context.Context, query *string, tags []string, limit, offset int32) ([]*models.LearningSummary, error)
	GetSimilar(ctx context.Context, flagKey string, tags []string) ([]*models.SimilarLearning, error)
}

type Handler struct {
	service   service
	validator *validator.Validate
}

func New(service service) *Handler {
	return &Handler{
		service:   service,
		validator: validator.New(),
	}
}
