package experiments

import (
	"context"
	"errors"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/dberrors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repo struct {
	db *pgxpool.Pool
	q  *storage.Queries
}

func New(db *pgxpool.Pool) *repo {
	return &repo{
		db: db,
		q:  storage.New(db),
	}
}

func (r *repo) CreateExperiment(ctx context.Context, flagKey, name string, traffic int16, variants []models.Variant, ownerID uuid.UUID) (*models.Experiment, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	qtx := r.q.WithTx(tx)

	experimentID := uuid.New()
	exp, err := qtx.CreateExperiment(ctx, storage.CreateExperimentParams{
		ExperimentID: experimentID,
		FlagKey:      flagKey,
		Name:         name,
		Status:       string(models.ExperimentStatusDraft),
		Traffic:      traffic,
		OwnerID:      ownerID,
	})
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

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return toModelExperiment(exp, modelVariants), nil
}

func (r *repo) GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error) {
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

	return toModelExperiment(exp, toModelVariants(variants)), nil
}

func (r *repo) ListExperiments(ctx context.Context, flagKey *string, status *models.ExperimentStatus, limit, offset int32) ([]models.Experiment, error) {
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

	exps, err := r.q.ListExperiments(ctx, arg)
	if err != nil {
		return nil, err
	}

	result := make([]models.Experiment, len(exps))
	for i, exp := range exps {
		result[i] = *toModelExperiment(exp, nil)
	}
	return result, nil
}

func (r *repo) UpdateExperimentStatus(ctx context.Context, id uuid.UUID, status models.ExperimentStatus) (*models.Experiment, error) {
	exp, err := r.q.UpdateExperimentStatus(ctx, storage.UpdateExperimentStatusParams{
		ID:     id,
		Status: string(status),
	})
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

	return toModelExperiment(exp, toModelVariants(variants)), nil
}

func (r *repo) CreateNewVersion(ctx context.Context, parentID uuid.UUID, flagKey, name *string, traffic *int16, variants []models.Variant) (*models.Experiment, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	qtx := r.q.WithTx(tx)

	arg := storage.CreateNewVersionParams{
		ParentID: parentID,
	}
	if flagKey != nil {
		arg.FlagKey = pgtype.Text{String: *flagKey, Valid: true}
	}
	if name != nil {
		arg.Name = pgtype.Text{String: *name, Valid: true}
	}
	if traffic != nil {
		arg.Traffic = pgtype.Int2{Int16: *traffic, Valid: true}
	}

	exp, err := qtx.CreateNewVersion(ctx, arg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errorz.ErrExperimentNotFound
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

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return toModelExperiment(exp, modelVariants), nil
}

func (r *repo) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	rows, err := r.q.DeleteExperiment(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errorz.ErrExperimentNotFound
	}
	return nil
}

func (r *repo) IsApproverAssigned(ctx context.Context, approverId, ownerId uuid.UUID) (bool, error) {
	res, err := r.q.IsApproverAssigned(ctx, storage.IsApproverAssignedParams{
		ApproverID: approverId,
		OwnerID:    ownerId,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return res, nil
}

func (r *repo) SetMinApprovalsRequired(ctx context.Context, experimenterID uuid.UUID, minApprovals int) error {
	err := r.q.SetMinApprovalsRequired(ctx, storage.SetMinApprovalsRequiredParams{
		UserID:       experimenterID,
		MinApprovals: int32(minApprovals),
	})
	if err != nil {
		if dberrors.IsForeignKeyViolation(err) {
			return errorz.ErrUserNotFound
		}
		return err
	}
	return nil
}

func (r *repo) GetMinApprovalsRequired(ctx context.Context, id uuid.UUID) (int32, error) {
	return r.q.GetMinApprovalsRequired(ctx, id)
}

func (r *repo) AddApprover(ctx context.Context, experimenterID, approverID uuid.UUID) error {
	err := r.q.AddApprover(ctx, storage.AddApproverParams{
		ExperimenterID: experimenterID,
		ApproverID:     approverID,
	})
	if err != nil {
		if dberrors.IsForeignKeyViolation(err) {
			return errorz.ErrUserNotFound
		}
		return err
	}
	return nil
}

func (r *repo) AddApprovalVote(ctx context.Context, id uuid.UUID, approverId uuid.UUID, ownerId uuid.UUID) (*models.ExperimentStatus, error) {
	// TODO: делать в одной транзакции

	err := r.q.AddApprovalVote(ctx, storage.AddApprovalVoteParams{
		ExperimentID: id,
		ApproverID:   approverId,
	})
	if err != nil {
		return nil, err
	}

	approvals, err := r.CountApprovals(ctx, id)
	if err != nil {
		return nil, err
	}

	neededApprovals, err := r.GetMinApprovalsRequired(ctx, ownerId)
	if err != nil {
		return nil, err
	}

	newStatus := models.ExperimentStatusReview
	if approvals >= neededApprovals {
		_, err := r.UpdateExperimentStatus(ctx, id, models.ExperimentStatusApproved)
		if err != nil {
			return nil, err
		}
		newStatus = models.ExperimentStatusApproved
	}

	return &newStatus, nil
}

func (r *repo) CountApprovals(ctx context.Context, id uuid.UUID) (int32, error) {
	return r.q.CountApprovals(ctx, id)
}

func (r *repo) ResetApprovals(ctx context.Context, id uuid.UUID) error {
	return r.q.ResetApprovals(ctx, id)
}

func (r *repo) LogExperimentAction(ctx context.Context, experimentID uuid.UUID, userID uuid.UUID, action string, comment *string) error {
	params := storage.LogExperimentActionParams{
		ExperimentID: experimentID,
		UserID:       userID,
		Action:       action,
	}
	if comment != nil {
		params.Comment = pgtype.Text{String: *comment, Valid: true}
	}
	return r.q.LogExperimentAction(ctx, params)
}

func toModelExperiment(e storage.Experiment, variants []models.Variant) *models.Experiment {
	return &models.Experiment{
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
