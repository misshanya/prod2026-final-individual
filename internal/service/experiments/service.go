package experiments

import (
	"context"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
)

type repo interface {
	CreateExperiment(ctx context.Context, flagKey, name string, traffic int16, variants []models.Variant, ownerId uuid.UUID) (*models.Experiment, error)
	GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error)
	ListExperiments(ctx context.Context, flagKey *string, status *models.ExperimentStatus, limit, offset int32) ([]models.Experiment, error)
	CreateNewVersion(ctx context.Context, parentID uuid.UUID, flagKey, name *string, traffic *int16, variants []models.Variant) (*models.Experiment, error)
	UpdateExperimentStatus(ctx context.Context, id uuid.UUID, status models.ExperimentStatus) (*models.Experiment, error)
	DeleteExperiment(ctx context.Context, id uuid.UUID) error
	IsApproverAssigned(ctx context.Context, approverId, ownerId uuid.UUID) (bool, error)
	AddApprovalVote(ctx context.Context, id uuid.UUID, approverId uuid.UUID) (*models.ExperimentStatus, error)
	LogExperimentAction(ctx context.Context, experimentID uuid.UUID, userID uuid.UUID, action string, comment *string) error
}

type service struct {
	repo repo
}

func New(repo repo) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) CreateExperiment(ctx context.Context, flagKey, name string, traffic int16, variants []models.Variant, ownerId uuid.UUID) (*models.Experiment, error) {
	return s.repo.CreateExperiment(ctx, flagKey, name, traffic, variants, ownerId)
}

func (s *service) GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error) {
	return s.repo.GetExperiment(ctx, id)
}

func (s *service) ListExperiments(ctx context.Context, flagKey *string, status *models.ExperimentStatus, limit, offset int32) ([]models.Experiment, error) {
	return s.repo.ListExperiments(ctx, flagKey, status, limit, offset)
}

func (s *service) UpdateExperiment(ctx context.Context, id uuid.UUID, flagKey, name *string, traffic *int16, variants []models.Variant) (*models.Experiment, error) {
	return s.repo.CreateNewVersion(ctx, id, flagKey, name, traffic, variants)
}

type Action string

const (
	ActionSubmit  Action = "SUBMIT"
	ActionApprove Action = "APPROVE"
	ActionReject  Action = "REJECT"
	ActionStart   Action = "START"
	ActionPause   Action = "PAUSE"
	ActionFinish  Action = "FINISH"
)

func (s *service) UpdateExperimentStatus(ctx context.Context, id uuid.UUID, callerRole models.UserRole, callerID uuid.UUID, action Action, comment *string) (*models.Experiment, error) {
	exp, err := s.repo.GetExperiment(ctx, id)
	if err != nil {
		return nil, err
	}

	switch action {
	case ActionSubmit:
		if exp.Status != models.ExperimentStatusDraft && exp.Status != models.ExperimentStatusRejected {
			return nil, errorz.ErrForbidden
		}
		if callerRole != models.UserRoleAdmin && callerRole != models.UserRoleApprover {
			return nil, errorz.ErrForbidden
		}
		err := s.repo.LogExperimentAction(ctx, id, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}
		return s.repo.UpdateExperimentStatus(ctx, id, models.ExperimentStatusReview)
	case ActionApprove:
		if exp.Status != models.ExperimentStatusReview {
			return nil, errorz.ErrForbidden
		}

		canApprove, err := s.canApproveOrReject(ctx, callerID, callerRole, exp.OwnerID)
		if err != nil {
			return nil, err
		}
		if !canApprove {
			return nil, errorz.ErrForbidden
		}

		// TODO: use UoW to begin tx (in all actions)

		err = s.repo.LogExperimentAction(ctx, id, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		newStatus, err := s.repo.AddApprovalVote(ctx, id, callerID)
		if err != nil {
			return nil, err
		}

		exp.Status = *newStatus
		return exp, nil
	case ActionReject:
		if exp.Status != models.ExperimentStatusReview {
			return nil, errorz.ErrForbidden
		}

		canReject, err := s.canApproveOrReject(ctx, callerID, callerRole, exp.OwnerID)
		if err != nil {
			return nil, err
		}
		if !canReject {
			return nil, errorz.ErrForbidden
		}

		if comment == nil || *comment == "" {
			return nil, errorz.ErrCommentRequired
		}

		err = s.repo.LogExperimentAction(ctx, id, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		updExp, err := s.repo.UpdateExperimentStatus(ctx, id, models.ExperimentStatusRejected)
		if err != nil {
			return nil, err
		}

		return updExp, nil
	case ActionStart:
		if exp.Status != models.ExperimentStatusApproved && callerRole != models.UserRoleAdmin {
			return nil, errorz.ErrForbidden
		}

		err = s.repo.LogExperimentAction(ctx, id, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		updExp, err := s.repo.UpdateExperimentStatus(ctx, id, models.ExperimentStatusRunning)
		if err != nil {
			return nil, err
		}
		return updExp, nil
	case ActionPause:
		if exp.Status != models.ExperimentStatusRunning {
			return nil, errorz.ErrForbidden
		}

		err = s.repo.LogExperimentAction(ctx, id, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		updExp, err := s.repo.UpdateExperimentStatus(ctx, id, models.ExperimentStatusPaused)
		if err != nil {
			return nil, err
		}
		return updExp, nil
	case ActionFinish:
		if exp.Status != models.ExperimentStatusRunning && exp.Status != models.ExperimentStatusPaused {
			return nil, errorz.ErrForbidden
		}

		err = s.repo.LogExperimentAction(ctx, id, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		updExp, err := s.repo.UpdateExperimentStatus(ctx, id, models.ExperimentStatusFinished)
		if err != nil {
			return nil, err
		}
		return updExp, nil
	default:
		return nil, errorz.ErrUnsupportedAction
	}
}

func (s *service) canApproveOrReject(ctx context.Context, userID uuid.UUID, role models.UserRole, ownerID uuid.UUID) (bool, error) {
	if role == models.UserRoleAdmin {
		return true, nil
	}

	if userID == ownerID {
		return false, nil
	}

	return s.repo.IsApproverAssigned(ctx, ownerID, userID)
}

func (s *service) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteExperiment(ctx, id)
}
