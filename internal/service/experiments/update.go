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

		var updatedExp *models.Experiment
		err := s.transactor.RunInTx(ctx, func(txCtx context.Context) error {
			err := s.repo.LogExperimentAction(txCtx, exp.ID, callerID, string(action), comment)
			if err != nil {
				return err
			}
			exp, err := s.repo.UpdateExperimentStatus(txCtx, exp.ID, models.ExperimentStatusReview)
			if err != nil {
				return err
			}
			updatedExp = exp
			return nil
		})
		if err != nil {
			return nil, err
		}
		return updatedExp, nil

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

		var newStatus *models.ExperimentStatus
		err = s.transactor.RunInTx(ctx, func(txCtx context.Context) error {
			err = s.repo.LogExperimentAction(txCtx, exp.ID, callerID, string(action), comment)
			if err != nil {
				return fmt.Errorf("failed to log exp action: %w", err)
			}

			s, err := s.repo.AddApprovalVote(txCtx, exp.ID, callerID, exp.OwnerID)
			if err != nil {
				return fmt.Errorf("failed to add approval vote: %w", err)
			}
			newStatus = s

			return nil
		})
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

		var updatedExp *models.Experiment
		err = s.transactor.RunInTx(ctx, func(txCtx context.Context) error {
			err := s.repo.LogExperimentAction(txCtx, exp.ID, callerID, string(action), comment)
			if err != nil {
				return err
			}
			exp, err := s.repo.UpdateExperimentStatus(txCtx, exp.ID, models.ExperimentStatusRejected)
			if err != nil {
				return err
			}
			updatedExp = exp
			return nil
		})
		if err != nil {
			return nil, err
		}
		return updatedExp, nil
	case models.ActionStart:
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

		var updatedExp *models.Experiment
		err = s.transactor.RunInTx(ctx, func(txCtx context.Context) error {
			err := s.repo.LogExperimentAction(txCtx, exp.ID, callerID, string(action), comment)
			if err != nil {
				return err
			}
			exp, err := s.repo.UpdateExperimentStatus(txCtx, exp.ID, models.ExperimentStatusRunning)
			if err != nil {
				return err
			}
			updatedExp = exp
			return nil
		})
		if err != nil {
			return nil, err
		}
		return updatedExp, nil
	case models.ActionPause:
		if exp.Status != models.ExperimentStatusRunning {
			return nil, errorz.ErrForbidden
		}

		var updatedExp *models.Experiment
		err = s.transactor.RunInTx(ctx, func(txCtx context.Context) error {
			err := s.repo.LogExperimentAction(txCtx, exp.ID, callerID, string(action), comment)
			if err != nil {
				return err
			}
			exp, err := s.repo.UpdateExperimentStatus(txCtx, exp.ID, models.ExperimentStatusPaused)
			if err != nil {
				return err
			}
			updatedExp = exp
			return nil
		})
		if err != nil {
			return nil, err
		}
		return updatedExp, nil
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

		var updatedExp *models.Experiment
		err := s.transactor.RunInTx(ctx, func(txCtx context.Context) error {
			err = s.repo.LogExperimentAction(txCtx, exp.ID, callerID, string(action), comment)
			if err != nil {
				return fmt.Errorf("failed to log exp action: %w", err)
			}

			updExp, err := s.repo.FinishExperiment(txCtx, exp.ID, *result, *comment)
			if err != nil {
				return fmt.Errorf("failed to finish experiment: %w", err)
			}
			updatedExp = updExp

			err = s.learningsService.Create(txCtx, models.Learning{
				ExperimentID:  exp.ExperimentID,
				Hypothesis:    result.Hypothesis,
				PrimaryMetric: result.PrimaryMetric,
				ResultType:    result.Type,
				Comment:       *comment,
				Tags:          result.Tags,
			})
			if err != nil {
				return fmt.Errorf("failed to save learning: %w", err)
			}

			if result.Type == "ROLLOUT" {
				winnerValue, err := s.repo.GetVariant(txCtx, *result.WinnerVariantID)
				if err != nil {
					return fmt.Errorf("failed to get variant: %w", err)
				}

				err = s.flagsService.UpdateDefaultValue(txCtx, exp.FlagKey, winnerValue.Value)
				if err != nil {
					return fmt.Errorf("failed to update default value: %w", err)
				}
			}

			err = s.notificationService.Enqueue(txCtx, models.Notification{
				EventType: "experiment_finished",
				Payload:   fmt.Sprintf("Эксперимент \"%s\" завершен!", exp.Name),
			},
				fmt.Sprintf("experiment_finished_%s", exp.ExperimentID.String()), 600,
			)
			if err != nil {
				return fmt.Errorf("failed to enqueue experiment finished notification: %w", err)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}

		return updatedExp, nil
	case models.ActionArchive:
		if exp.Status != models.ExperimentStatusFinished {
			return nil, errorz.ErrForbidden
		}

		var updatedExp *models.Experiment
		err = s.transactor.RunInTx(ctx, func(txCtx context.Context) error {
			err := s.repo.LogExperimentAction(txCtx, exp.ID, callerID, string(action), comment)
			if err != nil {
				return err
			}
			exp, err := s.repo.UpdateExperimentStatus(txCtx, exp.ID, models.ExperimentStatusArchived)
			if err != nil {
				return err
			}
			updatedExp = exp
			return nil
		})
		if err != nil {
			return nil, err
		}
		return updatedExp, nil
	default:
		return nil, errorz.ErrUnsupportedAction
	}
}
