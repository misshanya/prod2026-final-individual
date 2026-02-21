package experiments

import (
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	db *pgxpool.Pool
	q  *storage.Queries
}

func New(db *pgxpool.Pool) *Repo {
	return &Repo{
		db: db,
		q:  storage.New(db),
	}
}

func toModelExperiment(e storage.Experiment, variants []models.Variant) *models.Experiment {
	res := &models.Experiment{
		ID:           e.ID,
		ExperimentID: e.ExperimentID,
		FlagKey:      e.FlagKey,
		OwnerID:      e.OwnerID,
		Name:         e.Name,
		Status:       models.ExperimentStatus(e.Status),
		Version:      e.Version,
		Traffic:      e.Traffic,
		Variants:     variants,
	}
	if e.ResultType.Valid {
		res.ResultType = &e.ResultType.String
	}
	if e.ResultComment.Valid {
		res.Comment = &e.ResultComment.String
	}
	if e.WinnerVariantID.Valid {
		uid := e.WinnerVariantID.Bytes
		res.WinnerVariantID = (*uuid.UUID)(&uid)
	}
	if e.FinishedAt.Valid {
		t := e.FinishedAt.Time
		res.FinishedAt = &t
	}
	return res
}

func toModelVariant(v storage.ExperimentVariant) models.Variant {
	return models.Variant{
		ID:           v.ID,
		ExperimentID: v.ExperimentID,
		Name:         v.Name,
		Value:        v.Value,
		Weight:       v.Weight,
		IsControl:    v.IsControl,
	}
}

func toModelVariants(vs []storage.ExperimentVariant) []models.Variant {
	res := make([]models.Variant, len(vs))
	for i, v := range vs {
		res[i] = toModelVariant(v)
	}
	return res
}
