package experiments

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repo) GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error) {
	exp, err := r.q.GetLatestExperimentVersion(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentNotFound
		}
		return nil, err
	}

	variants, err := r.q.GetExperimentVariants(ctx, exp.ID)
	if err != nil {
		return nil, err
	}

	expModel := toModelExperiment(exp, toModelVariants(variants))

	if expModel.Status == models.ExperimentStatusRejected {
		comment, err := r.q.GetExperimentActionLogComment(ctx, exp.ID)
		if err != nil {
			slog.Error("failed to get experiment action log comment", "err", err.Error())
		} else {
			if comment.Valid {
				expModel.Comment = &comment.String
			}
		}
	}

	return expModel, nil
}

type VariantFromJSON struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Value     string    `json:"value"`
	Weight    int16     `json:"weight"`
	IsControl bool      `json:"is_control"`
}

func (r *Repo) ListExperiments(ctx context.Context, flagKey *string, status *models.ExperimentStatus, limit, offset int32) ([]models.Experiment, error) {
	arg := storage.ListExperimentsParams{
		Limit:  limit,
		Offset: offset,
	}
	if flagKey != nil {
		arg.FlagKey = pgtype.Text{String: *flagKey, Valid: true}
	}
	if status != nil {
		arg.Status = pgtype.Text{String: string(*status), Valid: true}
	}

	rows, err := r.q.ListExperiments(ctx, arg)
	if err != nil {
		return nil, err
	}

	result := make([]models.Experiment, len(rows))
	for i, row := range rows {
		var variants []VariantFromJSON
		if err := json.Unmarshal(row.Variants, &variants); err != nil {
			return nil, err
		}
		vars := make([]models.Variant, len(variants))
		for j, v := range variants {
			vars[j] = models.Variant{
				ID:           v.ID,
				ExperimentID: row.ID,
				Name:         v.Name,
				Value:        v.Value,
				Weight:       v.Weight,
				IsControl:    v.IsControl,
			}
		}
		result[i] = models.Experiment{
			ID:           row.ID,
			ExperimentID: row.ExperimentID,
			FlagKey:      row.FlagKey,
			OwnerID:      row.OwnerID,
			Name:         row.Name,
			Status:       models.ExperimentStatus(row.Status),
			Version:      row.Version,
			Traffic:      row.Traffic,
			Variants:     vars,
		}
	}
	return result, nil
}

func (r *Repo) GetActiveExperimentsCount(ctx context.Context, flagKey string, expID uuid.UUID) (int64, error) {
	return r.q.GetActiveExperimentsCount(ctx, storage.GetActiveExperimentsCountParams{
		FlagKey:      flagKey,
		ExperimentID: expID,
	})
}

func (r *Repo) GetVariant(ctx context.Context, variantID uuid.UUID) (*models.Variant, error) {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	v, err := q.GetVariant(ctx, variantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentVariantNotFound
		}
		return nil, err
	}
	variantModel := toModelVariant(v)
	return &variantModel, nil
}

func (r *Repo) GetExperimentVersions(ctx context.Context, expID uuid.UUID, limit, offset int32) ([]models.Experiment, error) {
	arg := storage.GetExperimentVersionsParams{
		ExperimentID: expID,
		Limit:        limit,
		Offset:       offset,
	}

	rows, err := r.q.GetExperimentVersions(ctx, arg)
	if err != nil {
		return nil, err
	}

	result := make([]models.Experiment, len(rows))
	for i, row := range rows {
		var variants []VariantFromJSON
		if err := json.Unmarshal(row.Variants, &variants); err != nil {
			return nil, err
		}
		vars := make([]models.Variant, len(variants))
		for j, v := range variants {
			vars[j] = models.Variant{
				ID:           v.ID,
				ExperimentID: row.ID,
				Name:         v.Name,
				Value:        v.Value,
				Weight:       v.Weight,
				IsControl:    v.IsControl,
			}
		}
		result[i] = models.Experiment{
			ID:           row.ID,
			ExperimentID: row.ExperimentID,
			FlagKey:      row.FlagKey,
			OwnerID:      row.OwnerID,
			Name:         row.Name,
			Status:       models.ExperimentStatus(row.Status),
			Version:      row.Version,
			Traffic:      row.Traffic,
			Variants:     vars,
		}
	}
	return result, nil
}
