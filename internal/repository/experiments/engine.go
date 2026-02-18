package experiments

import (
	"cmp"
	"context"
	"log/slog"
	"prod3-2026/internal/dsl"
	"prod3-2026/internal/engine"
	"prod3-2026/internal/models"
	"slices"
	"strconv"

	configtools "prod3-2026/pkg/engine_config"

	"github.com/expr-lang/expr"
	"github.com/google/uuid"
)

func (r *Repo) BuildEngineConfig(ctx context.Context) (*engine.Configuration, error) {
	dbFlags, err := r.q.GetAllFlags(ctx)
	if err != nil {
		return nil, err
	}

	dbExps, err := r.q.GetActiveExperiments(ctx)
	if err != nil {
		return nil, err
	}

	dbVariants, err := r.q.GetVariantsForActiveExperiments(ctx)
	if err != nil {
		return nil, err
	}

	globalHoldoutPercentStr, err := r.q.GetGlobalHoldoutPercent(ctx)
	if err != nil {
		return nil, err
	}
	globalHoldoutPercent, err := strToUint32(globalHoldoutPercentStr)
	if err != nil {
		slog.Default().Error("failed to parse global holdout percent, defaulting to 0", "error", err)
		globalHoldoutPercent = 0
	}

	tempExps := make(map[uuid.UUID]*engine.ExperimentConfig, len(dbExps))

	for _, e := range dbExps {
		exp := &engine.ExperimentConfig{
			ID:           e.ExperimentID,
			Name:         e.Name,
			Salt:         e.ExperimentID.String(),
			TrafficLimit: uint32(e.Traffic),
			Variants:     make([]engine.VariantConfig, 0),
		}
		if e.Targeting.Valid {
			normalized := dsl.Normalize(e.Targeting.String)
			p, err := expr.Compile(normalized)
			if err != nil {
				slog.Default().Error("failed to compile expression", "error", err)
				continue
			}
			exp.Targeting = p
		}
		tempExps[e.ID] = exp
	}

	for _, v := range dbVariants {
		exp, exists := tempExps[v.ExperimentID]
		if !exists {
			continue
		}

		variant := engine.VariantConfig{
			ID:        v.ID,
			Name:      v.Name,
			Value:     v.Value,
			BucketEnd: uint32(v.Weight),
		}

		exp.Variants = append(exp.Variants, variant)
	}

	for _, exp := range tempExps {
		var currentSum uint32 = 0
		for i := range exp.Variants {
			weight := exp.Variants[i].BucketEnd
			currentSum += weight
			exp.Variants[i].BucketEnd = currentSum
		}
	}

	expsByFlag := make(map[string][]engine.ExperimentConfig)
	conflictGroups := make(map[string][]uuid.UUID)
	for _, e := range dbExps {
		if exp, ok := tempExps[e.ID]; ok {
			expsByFlag[e.FlagKey] = append(expsByFlag[e.FlagKey], *exp)
		}
		groupKey := configtools.GetConflictKey(e.FlagKey)
		if groupKey != "" {
			conflictGroups[groupKey] = append(conflictGroups[groupKey], e.ExperimentID)
		}
	}
	for _, ids := range conflictGroups {
		slices.SortFunc(ids, func(a, b uuid.UUID) int {
			return cmp.Compare(a.String(), b.String())
		})
	}

	finalConfig := &engine.Configuration{
		Flags:                make(map[string]engine.FlagConfig, len(dbFlags)),
		GlobalHoldoutPercent: globalHoldoutPercent,
		ConflictGroups:       conflictGroups,
	}

	for _, f := range dbFlags {
		finalConfig.Flags[f.ID] = engine.FlagConfig{
			DefaultValue: f.DefaultValue,
			DataType:     models.FlagDataType(f.Datatype),
			Experiments:  expsByFlag[f.ID],
		}
	}

	return finalConfig, nil
}

func strToUint32(s string) (uint32, error) {
	v, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(v), nil
}
