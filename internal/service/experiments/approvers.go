package experiments

import (
	"context"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

func (s *service) AddApprover(ctx context.Context, experimenterID, approverID uuid.UUID) error {
	u, err := s.userService.GetUser(ctx, approverID)
	if err != nil {
		return err
	}
	if u.Role != models.UserRoleApprover {
		return errorz.ErrUserIsNotApprover
	}
	return s.repo.AddApprover(ctx, experimenterID, approverID)
}

func (s *service) SetMinApprovalsRequired(ctx context.Context, id uuid.UUID, minApprovals int) error {
	return s.repo.SetMinApprovalsRequired(ctx, id, minApprovals)
}

func (s *service) RemoveApprover(ctx context.Context, experimenterId, approverId uuid.UUID) error {
	return s.repo.RemoveApprover(ctx, experimenterId, approverId)
}

func (s *service) canApproveOrReject(ctx context.Context, userID uuid.UUID, role models.UserRole, ownerID uuid.UUID) (bool, error) {
	if role == models.UserRoleAdmin {
		return true, nil
	}

	if userID == ownerID {
		return false, nil
	}

	return s.repo.IsApproverAssigned(ctx, userID, ownerID)
}
