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
)

func (r *Repo) IsApproverAssigned(ctx context.Context, approverId, ownerId uuid.UUID) (bool, error) {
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

func (r *Repo) SetMinApprovalsRequired(ctx context.Context, experimenterID uuid.UUID, minApprovals int) error {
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

func (r *Repo) GetMinApprovalsRequired(ctx context.Context, id uuid.UUID) (int32, error) {
	return r.q.GetMinApprovalsRequired(ctx, id)
}

func (r *Repo) AddApprover(ctx context.Context, experimenterID, approverID uuid.UUID) error {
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

func (r *Repo) AddApprovalVote(ctx context.Context, id uuid.UUID, approverId uuid.UUID, ownerId uuid.UUID) (*models.ExperimentStatus, error) {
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

	err = qtx.AddApprovalVote(ctx, storage.AddApprovalVoteParams{
		ExperimentID: id,
		ApproverID:   approverId,
	})
	if err != nil {
		return nil, err
	}

	approvals, err := qtx.CountApprovals(ctx, id)
	if err != nil {
		return nil, err
	}

	neededApprovals, err := qtx.GetMinApprovalsRequired(ctx, ownerId)
	if err != nil {
		return nil, err
	}

	newStatus := models.ExperimentStatusReview
	if approvals >= neededApprovals {
		_, err := qtx.UpdateExperimentStatus(ctx, storage.UpdateExperimentStatusParams{
			ID:     id,
			Status: string(models.ExperimentStatusApproved),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, errorz.ErrExperimentNotFound
			}
			return nil, err
		}
		newStatus = models.ExperimentStatusApproved
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &newStatus, nil
}

func (r *Repo) ResetApprovals(ctx context.Context, id uuid.UUID) error {
	return r.q.ResetApprovals(ctx, id)
}

func (r *Repo) RemoveApprover(ctx context.Context, experimenterId, approverId uuid.UUID) error {
	return r.q.RemoveApprover(ctx, storage.RemoveApproverParams{
		ExperimenterID: experimenterId,
		ApproverID:     approverId,
	})
}
