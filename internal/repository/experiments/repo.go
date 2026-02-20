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
	"prod3-2026/pkg/dberrors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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
			slog.Default().Error("failed to get experiment action log comment", "err", err.Error())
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

func (r *Repo) UpdateExperimentStatus(ctx context.Context, id uuid.UUID, status models.ExperimentStatus) (*models.Experiment, error) {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}

	exp, err := q.UpdateExperimentStatus(ctx, storage.UpdateExperimentStatusParams{
		ID:     id,
		Status: string(status),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentNotFound
		}
		return nil, err
	}

	variants, err := q.GetExperimentVariants(ctx, exp.ID)
	if err != nil {
		return nil, err
	}

	return toModelExperiment(exp, toModelVariants(variants)), nil
}

func (r *Repo) FinishExperiment(ctx context.Context, id uuid.UUID, res models.ExperimentResult, comment string) (*models.Experiment, error) {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}

	var winnerID pgtype.UUID
	if res.WinnerVariantID != nil {
		winnerID = pgtype.UUID{Bytes: *res.WinnerVariantID, Valid: true}
	}

	row, err := q.FinishExperiment(ctx, storage.FinishExperimentParams{
		ID:              id,
		ResultType:      pgtype.Text{String: res.Type, Valid: true},
		WinnerVariantID: winnerID,
		ResultComment:   pgtype.Text{String: comment, Valid: true},
	})

	if err != nil {
		return nil, err
	}

	variants, err := q.GetExperimentVariants(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	return toModelExperiment(row, toModelVariants(variants)), nil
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

func (r *Repo) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	rows, err := r.q.DeleteExperiment(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errorz.ErrExperimentNotFound
	}
	return nil
}

func (r *Repo) LogExperimentAction(ctx context.Context, experimentID uuid.UUID, userID uuid.UUID, action string, comment *string) error {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	params := storage.LogExperimentActionParams{
		ExperimentID: experimentID,
		UserID:       userID,
		Action:       action,
	}
	if comment != nil {
		params.Comment = pgtype.Text{String: *comment, Valid: true}
	}
	return q.LogExperimentAction(ctx, params)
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
