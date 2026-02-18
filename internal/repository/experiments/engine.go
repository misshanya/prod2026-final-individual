package experiments

import (
	"context"
	"prod3-2026/internal/models"
	"strconv"

	"github.com/google/uuid"
)

func (r *Repo) GetActiveExperiments(ctx context.Context) ([]models.Experiment, error) {
	dbExps, err := r.q.GetActiveExperiments(ctx)
	if err != nil {
		return nil, err
	}

	dbVariants, err := r.q.GetVariantsForActiveExperiments(ctx)
	if err != nil {
		return nil, err
	}

	variantsByExpID := make(map[uuid.UUID][]models.Variant)
	for _, v := range dbVariants {
		variantsByExpID[v.ExperimentID] = append(variantsByExpID[v.ExperimentID], models.Variant{
			ID:     v.ID,
			Name:   v.Name,
			Value:  v.Value,
			Weight: v.Weight,
		})
	}

	experiments := make([]models.Experiment, 0, len(dbExps))
	for _, e := range dbExps {
		exp := models.Experiment{
			ID:           e.ID,
			ExperimentID: e.ExperimentID,
			Name:         e.Name,
			FlagKey:      e.FlagKey,
			Traffic:      e.Traffic,
			Variants:     variantsByExpID[e.ID],
		}

		if e.Targeting.Valid {
			exp.Targeting = e.Targeting.String
		}

		experiments = append(experiments, exp)
	}

	return experiments, nil
}

func (r *Repo) GetFlags(ctx context.Context) ([]models.Flag, error) {
	dbFlags, err := r.q.GetAllFlags(ctx)
	if err != nil {
		return nil, err
	}

	flags := make([]models.Flag, len(dbFlags))
	for i, f := range dbFlags {
		flags[i] = models.Flag{
			ID:           f.ID,
			DefaultValue: f.DefaultValue,
			Datatype:     models.FlagDataType(f.Datatype),
		}
	}

	return flags, nil
}

func (r *Repo) GetGlobalHoldout(ctx context.Context) (uint32, error) {
	holdout, err := r.q.GetGlobalHoldoutPercent(ctx)
	if err != nil {
		return 0, err
	}
	return strToUint32(holdout)
}

func strToUint32(s string) (uint32, error) {
	v, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(v), nil
}
