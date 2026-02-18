package engine

import (
	"cmp"
	"context"
	"log/slog"
	"prod3-2026/internal/dsl"
	configtools "prod3-2026/pkg/engine_config"
	"slices"

	"github.com/expr-lang/expr"
	"github.com/google/uuid"
)

func (e *Engine) newConfiguration(ctx context.Context) (*Configuration, error) {
	flags, err := e.expRepo.GetFlags(ctx)
	if err != nil {
		return nil, err
	}

	exps, err := e.expRepo.GetActiveExperiments(ctx)
	if err != nil {
		return nil, err
	}

	globalHoldout, err := e.expRepo.GetGlobalHoldout(ctx)
	if err != nil {
		return nil, err
	}

	config := &Configuration{
		Flags:                make(map[string]FlagConfig, len(flags)),
		ConflictGroups:       make(map[string][]uuid.UUID),
		GlobalHoldoutPercent: globalHoldout,
	}

	engineExps := make(map[uuid.UUID]ExperimentConfig)
	expsByFlag := make(map[string][]ExperimentConfig)

	for _, mExp := range exps {
		engVariants := make([]VariantConfig, len(mExp.Variants))
		var currentSum uint32 = 0

		for i, v := range mExp.Variants {
			weight := uint32(v.Weight)
			currentSum += weight

			engVariants[i] = VariantConfig{
				ID:        v.ID,
				Name:      v.Name,
				Value:     v.Value,
				BucketEnd: currentSum,
			}
		}

		expConfig := ExperimentConfig{
			ID:           mExp.ExperimentID,
			Name:         mExp.Name,
			Salt:         mExp.ExperimentID.String(),
			TrafficLimit: uint32(mExp.Traffic),
			Variants:     engVariants,
		}

		if mExp.Targeting != "" {
			normalized := dsl.Normalize(mExp.Targeting)
			if p, err := expr.Compile(normalized); err == nil {
				expConfig.Targeting = p
			} else {
				slog.Error("engine: invalid targeting", "id", mExp.ExperimentID, "err", err.Error())
			}
		}

		engineExps[mExp.ExperimentID] = expConfig

		expsByFlag[mExp.FlagKey] = append(expsByFlag[mExp.FlagKey], expConfig)

		groupKey := configtools.GetConflictKey(mExp.FlagKey)
		if groupKey != "" {
			config.ConflictGroups[groupKey] = append(config.ConflictGroups[groupKey], mExp.ExperimentID)
		}
	}

	for _, ids := range config.ConflictGroups {
		slices.SortFunc(ids, func(a, b uuid.UUID) int {
			return cmp.Compare(a.String(), b.String())
		})
	}

	for _, f := range flags {
		config.Flags[f.ID] = FlagConfig{
			DefaultValue: f.DefaultValue,
			DataType:     f.Datatype,
			Experiments:  expsByFlag[f.ID],
		}
	}

	return config, nil
}
