package experiments

import (
	"context"
	"fmt"
	"prod3-2026/internal/dsl"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/mappers"

	"github.com/google/uuid"
)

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

func (s *service) UpdateExperimentStatus(ctx context.Context, id uuid.UUID, callerRole models.UserRole, callerID uuid.UUID, action models.Action, comment *string, result *models.ExperimentResult) (*models.Experiment, error) {
	var exp *models.Experiment
	var res *models.Experiment

	err := s.transactor.RunInTx(ctx, func(txCtx context.Context) error {
		var err error
		exp, err = s.repo.GetExperiment(txCtx, id)
		if err != nil {
			return err
		}

		switch action {
		case models.ActionSubmit:
			res, err = s.submitExperiment(txCtx, exp, callerRole, callerID, action, comment)
		case models.ActionApprove:
			res, err = s.approveExperiment(txCtx, exp, callerRole, callerID, action, comment)
		case models.ActionReject:
			res, err = s.rejectExperiment(txCtx, exp, callerRole, callerID, action, comment)
		case models.ActionStart:
			res, err = s.startExperiment(txCtx, exp, callerRole, callerID, action, comment)
		case models.ActionPause:
			res, err = s.pauseExperiment(txCtx, exp, callerID, action, comment)
		case models.ActionFinish:
			res, err = s.finishExperiment(txCtx, exp, callerID, action, comment, result)
		case models.ActionArchive:
			res, err = s.archiveExperiment(txCtx, exp, callerID, action, comment)
		default:
			return errorz.ErrUnsupportedAction
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *service) submitExperiment(ctx context.Context, exp *models.Experiment, callerRole models.UserRole, callerID uuid.UUID, action models.Action, comment *string) (*models.Experiment, error) {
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
}

func (s *service) approveExperiment(ctx context.Context, exp *models.Experiment, callerRole models.UserRole, callerID uuid.UUID, action models.Action, comment *string) (*models.Experiment, error) {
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

	err = s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
	if err != nil {
		return nil, fmt.Errorf("failed to log exp action: %w", err)
	}

	newStatus, err := s.repo.AddApprovalVote(ctx, exp.ID, callerID, exp.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to add approval vote: %w", err)
	}

	exp.Status = *newStatus
	return exp, nil
}

func (s *service) rejectExperiment(ctx context.Context, exp *models.Experiment, callerRole models.UserRole, callerID uuid.UUID, action models.Action, comment *string) (*models.Experiment, error) {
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
	return s.repo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusRejected)
}

func (s *service) startExperiment(ctx context.Context, exp *models.Experiment, callerRole models.UserRole, callerID uuid.UUID, action models.Action, comment *string) (*models.Experiment, error) {
	if exp.Status != models.ExperimentStatusApproved && callerRole != models.UserRoleAdmin {
		return nil, errorz.ErrForbidden
	}

	count, err := s.repo.GetActiveExperimentsCount(ctx, exp.FlagKey, exp.ExperimentID)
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
	return s.repo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusRunning)
}

func (s *service) pauseExperiment(ctx context.Context, exp *models.Experiment, callerID uuid.UUID, action models.Action, comment *string) (*models.Experiment, error) {
	if exp.Status != models.ExperimentStatusRunning {
		return nil, errorz.ErrForbidden
	}

	err := s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusPaused)
}

func (s *service) finishExperiment(ctx context.Context, exp *models.Experiment, callerID uuid.UUID, action models.Action, comment *string, result *models.ExperimentResult) (*models.Experiment, error) {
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

	err := s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
	if err != nil {
		return nil, fmt.Errorf("failed to log exp action: %w", err)
	}

	updatedExp, err := s.repo.FinishExperiment(ctx, exp.ID, *result, *comment)
	if err != nil {
		return nil, fmt.Errorf("failed to finish experiment: %w", err)
	}

	err = s.learningsService.Create(ctx, models.Learning{
		ExperimentID:  exp.ExperimentID,
		Hypothesis:    result.Hypothesis,
		PrimaryMetric: result.PrimaryMetric,
		ResultType:    result.Type,
		Comment:       *comment,
		Tags:          result.Tags,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to save learning: %w", err)
	}

	if result.Type == "ROLLOUT" {
		winnerValue, err := s.repo.GetVariant(ctx, *result.WinnerVariantID)
		if err != nil {
			return nil, fmt.Errorf("failed to get variant: %w", err)
		}

		err = s.flagsService.UpdateDefaultValue(ctx, exp.FlagKey, winnerValue.Value)
		if err != nil {
			return nil, fmt.Errorf("failed to update default value: %w", err)
		}
	}

	err = s.notificationService.Enqueue(ctx, models.Notification{
		EventType: "experiment_finished",
		Payload:   fmt.Sprintf("Эксперимент \"%s\" завершен!", exp.Name),
	},
		fmt.Sprintf("experiment_finished_%s", exp.ExperimentID.String()), 600,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to enqueue experiment finished notification: %w", err)
	}
	return updatedExp, nil
}

func (s *service) archiveExperiment(ctx context.Context, exp *models.Experiment, callerID uuid.UUID, action models.Action, comment *string) (*models.Experiment, error) {
	if exp.Status != models.ExperimentStatusFinished {
		return nil, errorz.ErrForbidden
	}

	err := s.repo.LogExperimentAction(ctx, exp.ID, callerID, string(action), comment)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusArchived)
}
