package experiments

import (
	"context"
	"errors"
	"log/slog"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/dberrors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repo) CreateExperiment(ctx context.Context, flagKey, name string, traffic int16, targeting *string, variants []models.Variant, ownerID uuid.UUID, metrics []models.ExperimentMetricBind) (*models.Experiment, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			slog.Default().Error("failed to rollback transaction", "error", err)
		}
	}()

	qtx := r.q.WithTx(tx)

	experimentID := uuid.New()
	params := storage.CreateExperimentParams{
		ExperimentID: experimentID,
		FlagKey:      flagKey,
		Name:         name,
		Status:       string(models.ExperimentStatusDraft),
		Traffic:      traffic,
		OwnerID:      ownerID,
	}
	if targeting != nil {
		params.Targeting = pgtype.Text{String: *targeting, Valid: true}
	}
	exp, err := qtx.CreateExperiment(ctx, params)
	if err != nil {
		if dberrors.IsForeignKeyViolation(err) {
			return nil, errorz.ErrFlagNotFound
		}
		return nil, err
	}

	modelVariants := make([]models.Variant, len(variants))
	for i, v := range variants {
		sv, err := qtx.CreateExperimentVariant(ctx, storage.CreateExperimentVariantParams{
			ExperimentID: exp.ID,
			Name:         v.Name,
			Value:        v.Value,
			Weight:       v.Weight,
			IsControl:    v.IsControl,
		})
		if err != nil {
			return nil, err
		}
		modelVariants[i] = toModelVariant(sv)
	}

	for _, m := range metrics {
		err := qtx.BindMetricToExperiment(ctx, storage.BindMetricToExperimentParams{
			ExperimentID: exp.ExperimentID,
			MetricID:     m.MetricID,
			IsPrimary:    m.IsPrimary,
		})
		if err != nil {
			if dberrors.IsForeignKeyViolation(err) {
				return nil, errorz.ErrMetricNotFound
			}
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return toModelExperiment(exp, modelVariants), nil
}

func (r *Repo) CreateNewVersion(ctx context.Context, parentID uuid.UUID, name *string, traffic *int16, targeting *string, variants *[]models.Variant, metrics *[]models.ExperimentMetricBind) (*models.Experiment, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			slog.Default().Error("failed to rollback transaction", "error", err)
		}
	}()

	qtx := r.q.WithTx(tx)

	arg := storage.CreateNewVersionParams{
		ParentID: parentID,
	}
	if name != nil {
		arg.Name = pgtype.Text{String: *name, Valid: true}
	}
	if traffic != nil {
		arg.Traffic = pgtype.Int2{Int16: *traffic, Valid: true}
	}
	if targeting != nil {
		arg.Targeting = pgtype.Text{String: *targeting, Valid: true}
	}

	exp, err := qtx.CreateNewVersion(ctx, arg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentNotFound
		}
		return nil, err
	}

	var modelVariants []models.Variant
	if variants != nil {
		modelVariants = make([]models.Variant, len(*variants))
		for i, v := range *variants {
			sv, err := qtx.CreateExperimentVariant(ctx, storage.CreateExperimentVariantParams{
				ExperimentID: exp.ID,
				Name:         v.Name,
				Value:        v.Value,
				Weight:       v.Weight,
				IsControl:    v.IsControl,
			})
			if err != nil {
				return nil, err
			}
			modelVariants[i] = toModelVariant(sv)
		}
	} else {
		variantsDb, err := qtx.GetExperimentVariants(ctx, exp.ExperimentID)
		if err != nil {
			return nil, err
		}
		modelVariants = make([]models.Variant, len(variantsDb))
		for i, v := range variantsDb {
			modelVariants[i] = toModelVariant(v)
		}
	}

	if metrics != nil {
		// сбрасываем текущие метрики, связанные с экспериментом
		err := qtx.ResetMetricsForExperiment(ctx, exp.ExperimentID)
		if err != nil {
			return nil, err
		}

		for _, m := range *metrics {
			err := qtx.BindMetricToExperiment(ctx, storage.BindMetricToExperimentParams{
				ExperimentID: exp.ExperimentID,
				MetricID:     m.MetricID,
				IsPrimary:    m.IsPrimary,
			})
			if err != nil {
				if dberrors.IsForeignKeyViolation(err) {
					return nil, errorz.ErrMetricNotFound
				}
				return nil, err
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return toModelExperiment(exp, modelVariants), nil
}
