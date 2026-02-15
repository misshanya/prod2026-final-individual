package experiments

import (
	"context"
	"prod3-2026/internal/dsl"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/mappers"

	"github.com/google/uuid"
)

func (s *service) CreateExperiment(ctx context.Context, flagKey, name string, traffic int16, targeting *string, variants []models.Variant, ownerId uuid.UUID, metrics []models.ExperimentMetricBind) (*models.Experiment, error) {
	if targeting != nil {
		if err := dsl.Validate(*targeting); err != nil {
			return nil, err
		}
	}

	flag, err := s.flagsService.GetFlag(ctx, flagKey)
	if err != nil {
		return nil, err
	}

	for _, variant := range variants {
		_, err := mappers.ToFlagValue(variant.Value, flag.Datatype)
		if err != nil {
			return nil, errorz.ErrInvalidValueType
		}
	}

	return s.repo.CreateExperiment(ctx, flagKey, name, traffic, targeting, variants, ownerId, metrics)
}
