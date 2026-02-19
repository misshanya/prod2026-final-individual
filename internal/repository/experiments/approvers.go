package experiments

import (
	"context"
	"errors"
	"fmt"
	"prod3-2026/internal/db/sqlc/storage"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"
	"prod3-2026/pkg/dberrors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *Repo) IsApproverAssigned(ctx context.Context, approverId, ownerId uuid.UUID) (bool, error) {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	res, err := q.IsApproverAssigned(ctx, storage.IsApproverAssignedParams{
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
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	err := q.SetMinApprovalsRequired(ctx, storage.SetMinApprovalsRequiredParams{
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
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	return q.GetMinApprovalsRequired(ctx, id)
}

func (r *Repo) AddApprover(ctx context.Context, experimenterID, approverID uuid.UUID) error {
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	err := q.AddApprover(ctx, storage.AddApproverParams{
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
	var q *storage.Queries
	tx := repository.ExtractTx(ctx)
	if tx != nil {
		q = r.q.WithTx(tx)
	} else {
		q = r.q
	}
	err := q.AddApprovalVote(ctx, storage.AddApprovalVoteParams{
		ExperimentID: id,
		ApproverID:   approverId,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add approval vote: %w", err)
	}

	approvals, err := q.CountApprovals(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to count approvals: %w", err)
	}

	neededApprovals, err := q.GetMinApprovalsRequired(ctx, ownerId)
	if err != nil {
		return nil, fmt.Errorf("failed to get min approvals: %w", err)
	}

	newStatus := models.ExperimentStatusReview
	if approvals >= neededApprovals {
		_, err := q.UpdateExperimentStatus(ctx, storage.UpdateExperimentStatusParams{
			ID:     id,
			Status: string(models.ExperimentStatusApproved),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, errorz.ErrExperimentNotFound
			}
			return nil, fmt.Errorf("failed to update experiment status: %w", err)
		}
		newStatus = models.ExperimentStatusApproved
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
