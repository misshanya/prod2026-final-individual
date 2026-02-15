package experiments

import (
	"context"
	"prod3-2026/internal/dsl"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/mappers"
	"time"

	"github.com/google/uuid"
)

type repo interface {
	CreateExperiment(ctx context.Context, flagKey, name string, traffic int16, targeting *string, variants []models.Variant, ownerId uuid.UUID, metrics []models.ExperimentMetricBind) (*models.Experiment, error)
	GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error)
	ListExperiments(ctx context.Context, flagKey *string, status *models.ExperimentStatus, limit, offset int32) ([]models.Experiment, error)
	CreateNewVersion(ctx context.Context, parentID uuid.UUID, name *string, traffic *int16, targeting *string, variants *[]models.Variant, metrics *[]models.ExperimentMetricBind) (*models.Experiment, error)
	UpdateExperimentStatus(ctx context.Context, id uuid.UUID, status models.ExperimentStatus) (*models.Experiment, error)
	DeleteExperiment(ctx context.Context, id uuid.UUID) error
	IsApproverAssigned(ctx context.Context, approverId, ownerId uuid.UUID) (bool, error)
	AddApprovalVote(ctx context.Context, id uuid.UUID, approverId uuid.UUID, ownerId uuid.UUID) (*models.ExperimentStatus, error)
	LogExperimentAction(ctx context.Context, experimentID uuid.UUID, userID uuid.UUID, action string, comment *string) error
	AddApprover(ctx context.Context, experimenterID, approverID uuid.UUID) error
	SetMinApprovalsRequired(ctx context.Context, id uuid.UUID, minApprovals int) error
	RemoveApprover(ctx context.Context, experimenterId, approverId uuid.UUID) error
	FinishExperiment(ctx context.Context, id uuid.UUID, result models.ExperimentResult, comment string) (*models.Experiment, error)
	GetActiveExperimentsCount(ctx context.Context, flagKey string) (int64, error)
	GetMetricsDefs(ctx context.Context, expID uuid.UUID) ([]models.MetricDef, error)
	GetVariantStats(ctx context.Context, expID uuid.UUID, metricName string, from, to time.Time) ([]models.VariantStat, error)
	GetVariant(ctx context.Context, variantID uuid.UUID) (*models.Variant, error)
}

type userService interface {
	GetUser(ctx context.Context, id uuid.UUID) (*models.User, error)
}

type flagsService interface {
	GetFlag(ctx context.Context, id string) (*models.Flag, error)
	UpdateDefaultValue(ctx context.Context, id string, defaultValue string) error
}

type service struct {
	repo         repo
	userService  userService
	flagsService flagsService
}

func New(repo repo, userService userService, flagsService flagsService) *service {
	return &service{
		repo:         repo,
		userService:  userService,
		flagsService: flagsService,
	}
}

func (s *service) CreateExperiment(ctx context.Context, flagKey, name string, traffic int16, targeting *string, variants []models.Variant, ownerId uuid.UUID, metrics []models.ExperimentMetricBind) (*models.Experiment, error) {
	if targeting != nil {
		if err := dsl.Validate(*targeting); err != nil {
			return nil, err
		}
	}

	flag, err := s.flagsService.GetFlag(ctx, flagKey)
	if err != nil {
		return nil, err
	}

	for _, variant := range variants {
		_, err := mappers.ToFlagValue(variant.Value, flag.Datatype)
		if err != nil {
			return nil, errorz.ErrInvalidValueType
		}
	}

	return s.repo.CreateExperiment(ctx, flagKey, name, traffic, targeting, variants, ownerId, metrics)
}

func (s *service) GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error) {
	return s.repo.GetExperiment(ctx, id)
}

func (s *service) ListExperiments(ctx context.Context, flagKey *string, status *models.ExperimentStatus, limit, offset int32) ([]models.Experiment, error) {
	return s.repo.ListExperiments(ctx, flagKey, status, limit, offset)
}

func (s *service) UpdateExperiment(ctx context.Context, id uuid.UUID, name *string, traffic *int16, targeting *string, variants *[]models.Variant, metrics *[]models.ExperimentMetricBind, callerId uuid.UUID, callerRole models.UserRole) (*models.Experiment, error) {
	if targeting != nil {
		if err := dsl.Validate(*targeting); err != nil {
			return nil, err
		}
	}

	if variants != nil {
		oldExp, err := s.GetExperiment(ctx, id)
		if err != nil {
			return nil, err
		}

		flag, err := s.flagsService.GetFlag(ctx, oldExp.FlagKey)
		if err != nil {
			return nil, err
		}

		for _, variant := range *variants {
			_, err := mappers.ToFlagValue(variant.Value, flag.Datatype)
			if err != nil {
				return nil, errorz.ErrInvalidValueType
			}
		}
	}

	exp, err := s.repo.GetExperiment(ctx, id)
	if err != nil {
		return nil, err
	}

	if exp.Status != models.ExperimentStatusDraft && exp.Status != models.ExperimentStatusRejected {
		return nil, errorz.ErrForbidden
	}

	if callerRole != models.UserRoleAdmin && exp.OwnerID != callerId {
		return nil, errorz.ErrForbidden
	}

	if traffic == nil && variants != nil {
		var weightSum int
		for _, variant := range *variants {
			weightSum += int(variant.Weight)
		}
		if weightSum != int(exp.Traffic) {
			return nil, errorz.ErrInvalidWeightSum
		}
	}

	return s.repo.CreateNewVersion(ctx, id, name, traffic, targeting, variants, metrics)
}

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

func (s *service) UpdateExperimentStatus(ctx context.Context, id uuid.UUID, callerRole models.UserRole, callerID uuid.UUID, action models.Action, comment *string, result *models.ExperimentResult) (*models.Experiment, error) {
	exp, err := s.repo.GetExperiment(ctx, id)
	if err != nil {
		return nil, err
	}

	switch action {
	case models.ActionSubmit:
		if exp.Status != models.ExperimentStatusDraft && exp.Status != models.ExperimentStatusRejected {
			return nil, errorz.ErrForbidden
		}
		if callerRole != models.UserRoleAdmin && callerRole != models.UserRoleExperimenter {
			return nil, errorz.ErrForbidden
		}
		err := s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}
		return s.repo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusReview)
	case models.ActionApprove:
		if exp.Status != models.ExperimentStatusReview {
			return nil, errorz.ErrForbidden
		}
		if callerRole != models.UserRoleAdmin && callerRole != models.UserRoleApprover {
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

		err = s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		newStatus, err := s.repo.AddApprovalVote(ctx, exp.ID, callerID, exp.OwnerID)
		if err != nil {
			return nil, err
		}

		exp.Status = *newStatus
		return exp, nil
	case models.ActionReject:
		if exp.Status != models.ExperimentStatusReview {
			return nil, errorz.ErrForbidden
		}
		if callerRole != models.UserRoleAdmin && callerRole != models.UserRoleApprover {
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

		err = s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		updExp, err := s.repo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusRejected)
		if err != nil {
			return nil, err
		}

		return updExp, nil
	case models.ActionStart:
		if exp.Status != models.ExperimentStatusApproved && callerRole != models.UserRoleAdmin {
			return nil, errorz.ErrForbidden
		}

		count, err := s.repo.GetActiveExperimentsCount(ctx, exp.FlagKey)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, errorz.ErrActiveExperimentExists
		}

		err = s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		updExp, err := s.repo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusRunning)
		if err != nil {
			return nil, err
		}
		return updExp, nil
	case models.ActionPause:
		if exp.Status != models.ExperimentStatusRunning {
			return nil, errorz.ErrForbidden
		}

		err = s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		updExp, err := s.repo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusPaused)
		if err != nil {
			return nil, err
		}
		return updExp, nil
	case models.ActionFinish:
		if exp.Status != models.ExperimentStatusRunning && exp.Status != models.ExperimentStatusPaused {
			return nil, errorz.ErrForbidden
		}

		if comment == nil || *comment == "" {
			return nil, errorz.ErrCommentRequired
		}

		if result == nil {
			return nil, errorz.ErrResultRequired
		}

		if result.Type == "ROLLOUT" && result.WinnerVariantID == nil {
			return nil, errorz.ErrWinnerVariantRequired
		}

		err = s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		updExp, err := s.repo.FinishExperiment(ctx, exp.ID, *result, *comment)
		if err != nil {
			return nil, err
		}

		if result.Type == "ROLLOUT" {
			winnerValue, err := s.repo.GetVariant(ctx, *result.WinnerVariantID)
			if err != nil {
				return nil, err
			}

			err = s.flagsService.UpdateDefaultValue(ctx, exp.FlagKey, winnerValue.Value)
			if err != nil {
				return nil, err
			}
		}

		return updExp, nil
	case models.ActionArchive:
		if exp.Status != models.ExperimentStatusFinished {
			return nil, errorz.ErrForbidden
		}

		err = s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
		if err != nil {
			return nil, err
		}

		updExp, err := s.repo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusArchived)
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

	return s.repo.IsApproverAssigned(ctx, userID, ownerID)
}

func (s *service) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteExperiment(ctx, id)
}

func (s *service) RemoveApprover(ctx context.Context, experimenterId, approverId uuid.UUID) error {
	return s.repo.RemoveApprover(ctx, experimenterId, approverId)
}
