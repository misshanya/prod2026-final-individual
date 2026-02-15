package flags

import (
	"context"
	"prod3-2026/internal/models"
)

type repo interface {
	CreateFlag(ctx context.Context, id string, defaultValue string, datatype models.FlagDataType) (*models.Flag, error)
	GetFlag(ctx context.Context, id string) (*models.Flag, error)
	ListFlags(ctx context.Context, limit, offset int32) ([]*models.Flag, error)
	UpdateFlag(ctx context.Context, id string, defaultValue *string, datatype *models.FlagDataType) (*models.Flag, error)
	DeleteFlag(ctx context.Context, id string) error
	UpdateDefaultValue(ctx context.Context, id string, defaultValue string) error
}

type service struct {
	repo repo
}

func New(repo repo) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) CreateFlag(ctx context.Context, id string, defaultValue string, datatype models.FlagDataType) (*models.Flag, error) {
	return s.repo.CreateFlag(ctx, id, defaultValue, datatype)
}

func (s *service) GetFlag(ctx context.Context, id string) (*models.Flag, error) {
	return s.repo.GetFlag(ctx, id)
}

func (s *service) ListFlags(ctx context.Context, limit, offset int32) ([]*models.Flag, error) {
	return s.repo.ListFlags(ctx, limit, offset)
}

func (s *service) UpdateFlag(ctx context.Context, id string, defaultValue *string, datatype *models.FlagDataType) (*models.Flag, error) {
	return s.repo.UpdateFlag(ctx, id, defaultValue, datatype)
}

func (s *service) DeleteFlag(ctx context.Context, id string) error {
	return s.repo.DeleteFlag(ctx, id)
}

func (s *service) UpdateDefaultValue(ctx context.Context, id string, defaultValue string) error {
	return s.repo.UpdateDefaultValue(ctx, id, defaultValue)
}
