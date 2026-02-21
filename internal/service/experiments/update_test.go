package experiments

import (
	"context"
	"errors"
	"testing"

	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_UpdateExperiment(t *testing.T) {
	id := uuid.New()
	ownerID := uuid.New()
	callerID := ownerID // Caller is owner
	type args struct {
		id         uuid.UUID
		name       *string
		traffic    *int16
		targeting  *string
		variants   *[]models.Variant
		metrics    *[]models.ExperimentMetricBind
		callerId   uuid.UUID
		callerRole models.UserRole
	}
	type deps struct {
		repo         *mockrepo
		userService  *mockuserService
		flagsService *mockflagsService
		transactor   *mocktransactor
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    *models.Experiment
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				id:         id,
				variants:   &[]models.Variant{},
				metrics:    &[]models.ExperimentMetricBind{},
				callerId:   callerID,
				callerRole: models.UserRoleExperimenter,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, id).Return(&models.Experiment{ID: id, FlagKey: "key", OwnerID: ownerID, Status: models.ExperimentStatusDraft}, nil)
				d.repo.EXPECT().GetMetricsDefs(mock.Anything, id).Return([]models.MetricDef{}, nil)
				d.flagsService.EXPECT().GetFlag(mock.Anything, "key").Return(&models.Flag{Datatype: models.FlagDataTypeString}, nil)
				d.repo.EXPECT().CreateNewVersion(mock.Anything, id, (*string)(nil), (*int16)(nil), (*string)(nil), mock.AnythingOfType("*[]models.Variant"), mock.AnythingOfType("*[]models.ExperimentMetricBind")).
					Return(&models.Experiment{ID: id}, nil)
			},
			want:    &models.Experiment{ID: id},
			wantErr: false,
		},
		{
			name: "error",
			args: args{
				id:         id,
				variants:   &[]models.Variant{},
				metrics:    &[]models.ExperimentMetricBind{},
				callerId:   callerID,
				callerRole: models.UserRoleExperimenter,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, id).Return(&models.Experiment{ID: id, FlagKey: "key", OwnerID: ownerID, Status: models.ExperimentStatusDraft}, nil)
				d.repo.EXPECT().GetMetricsDefs(mock.Anything, id).Return([]models.MetricDef{}, nil)
				d.flagsService.EXPECT().GetFlag(mock.Anything, "key").Return(&models.Flag{Datatype: models.FlagDataTypeString}, nil)
				d.repo.EXPECT().CreateNewVersion(mock.Anything, id, (*string)(nil), (*int16)(nil), (*string)(nil), mock.AnythingOfType("*[]models.Variant"), mock.AnythingOfType("*[]models.ExperimentMetricBind")).
					Return(nil, errors.New("error"))
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			userService := newMockuserService(t)
			flagsService := newMockflagsService(t)
			notificationService := newMocknotificationService(t)
			learningsService := newMocklearningsService(t)
			transactor := newMocktransactor(t)
			s := New(repo, userService, flagsService, notificationService, learningsService, transactor)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService, flagsService: flagsService, transactor: transactor})
			}
			got, err := s.UpdateExperiment(context.Background(), tt.args.id, tt.args.name, tt.args.traffic, tt.args.targeting, tt.args.variants, tt.args.metrics, tt.args.callerId, tt.args.callerRole)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_UpdateExperimentStatus(t *testing.T) {
	expID := uuid.New()
	callerID := uuid.New()
	ownerID := uuid.New()
	winnerID := uuid.New()
	comment := "comment"

	type args struct {
		id         uuid.UUID
		callerRole models.UserRole
		callerID   uuid.UUID
		action     models.Action
		result     *models.ExperimentResult
		comment    *string
	}
	type deps struct {
		repo                *mockrepo
		userService         *mockuserService
		flagsService        *mockflagsService
		notificationService *mocknotificationService
		learningsService    *mocklearningsService
		transactor          *mocktransactor
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    *models.Experiment
		wantErr bool
		errIs   error
	}{
		{
			name: "get experiment error",
			args: args{
				id:     expID,
				action: models.ActionSubmit,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(nil, errors.New("error"))
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
			},
			wantErr: true,
		},
		{
			name: "submit success",
			args: args{
				id:         expID,
				callerRole: models.UserRoleExperimenter,
				callerID:   callerID,
				action:     models.ActionSubmit,
				comment:    &comment,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusDraft}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.EXPECT().LogExperimentAction(mock.Anything, expID, callerID, string(models.ActionSubmit), &comment).Return(nil)
				d.repo.EXPECT().UpdateExperimentStatus(mock.Anything, expID, models.ExperimentStatusReview).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusReview}, nil)
			},
			want:    &models.Experiment{ID: expID, Status: models.ExperimentStatusReview},
			wantErr: false,
		},
		{
			name: "submit forbidden status",
			args: args{
				id:         expID,
				callerRole: models.UserRoleExperimenter,
				action:     models.ActionSubmit,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusReview}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
			},
			wantErr: true,
			errIs:   errorz.ErrForbidden,
		},
		{
			name: "submit forbidden role",
			args: args{
				id:         expID,
				callerRole: models.UserRoleViewer,
				action:     models.ActionSubmit,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusDraft}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
			},
			wantErr: true,
			errIs:   errorz.ErrForbidden,
		},
		{
			name: "approve success",
			args: args{
				id:         expID,
				callerRole: models.UserRoleApprover,
				callerID:   callerID,
				action:     models.ActionApprove,
				comment:    &comment,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, OwnerID: ownerID, Status: models.ExperimentStatusReview}, nil)
				d.repo.EXPECT().IsApproverAssigned(mock.Anything, callerID, ownerID).Return(true, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.EXPECT().LogExperimentAction(mock.Anything, expID, callerID, string(models.ActionApprove), &comment).Return(nil)
				status := models.ExperimentStatusApproved
				d.repo.EXPECT().AddApprovalVote(mock.Anything, expID, callerID, ownerID).Return(&status, nil)
			},
			want:    &models.Experiment{ID: expID, OwnerID: ownerID, Status: models.ExperimentStatusApproved},
			wantErr: false,
		},
		{
			name: "approve forbidden role",
			args: args{
				id:         expID,
				callerRole: models.UserRoleExperimenter,
				action:     models.ActionApprove,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusReview}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
			},
			wantErr: true,
			errIs:   errorz.ErrForbidden,
		},
		{
			name: "approve forbidden self",
			args: args{
				id:         expID,
				callerRole: models.UserRoleApprover,
				callerID:   ownerID,
				action:     models.ActionApprove,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, OwnerID: ownerID, Status: models.ExperimentStatusReview}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
			},
			wantErr: true,
			errIs:   errorz.ErrForbidden,
		},
		{
			name: "approve forbidden not assigned",
			args: args{
				id:         expID,
				callerRole: models.UserRoleApprover,
				callerID:   callerID,
				action:     models.ActionApprove,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, OwnerID: ownerID, Status: models.ExperimentStatusReview}, nil)
				d.repo.EXPECT().IsApproverAssigned(mock.Anything, callerID, ownerID).Return(false, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
			},
			wantErr: true,
			errIs:   errorz.ErrForbidden,
		},
		{
			name: "reject success",
			args: args{
				id:         expID,
				callerRole: models.UserRoleApprover,
				callerID:   callerID,
				action:     models.ActionReject,
				comment:    &comment,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, OwnerID: ownerID, Status: models.ExperimentStatusReview}, nil)
				d.repo.EXPECT().IsApproverAssigned(mock.Anything, callerID, ownerID).Return(true, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.EXPECT().LogExperimentAction(mock.Anything, expID, callerID, string(models.ActionReject), &comment).Return(nil)
				d.repo.EXPECT().UpdateExperimentStatus(mock.Anything, expID, models.ExperimentStatusRejected).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusRejected}, nil)
			},
			want:    &models.Experiment{ID: expID, Status: models.ExperimentStatusRejected},
			wantErr: false,
		},
		{
			name: "reject missing comment",
			args: args{
				id:         expID,
				callerRole: models.UserRoleApprover,
				callerID:   callerID,
				action:     models.ActionReject,
				comment:    nil,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, OwnerID: ownerID, Status: models.ExperimentStatusReview}, nil)
				d.repo.EXPECT().IsApproverAssigned(mock.Anything, callerID, ownerID).Return(true, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
			},
			wantErr: true,
			errIs:   errorz.ErrCommentRequired,
		},
		{
			name: "start success",
			args: args{
				id:         expID,
				callerRole: models.UserRoleAdmin,
				callerID:   callerID,
				action:     models.ActionStart,
				comment:    &comment,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, ExperimentID: expID, FlagKey: "key", Status: models.ExperimentStatusApproved}, nil)
				d.repo.EXPECT().GetActiveExperimentsCount(mock.Anything, "key", expID).Return(int64(0), nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.EXPECT().LogExperimentAction(mock.Anything, expID, callerID, string(models.ActionStart), &comment).Return(nil)
				d.repo.EXPECT().UpdateExperimentStatus(mock.Anything, expID, models.ExperimentStatusRunning).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusRunning}, nil)
			},
			want:    &models.Experiment{ID: expID, Status: models.ExperimentStatusRunning},
			wantErr: false,
		},
		{
			name: "start forbidden status",
			args: args{
				id:         expID,
				callerRole: models.UserRoleExperimenter,
				action:     models.ActionStart,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusDraft}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
			},
			wantErr: true,
			errIs:   errorz.ErrForbidden,
		},
		{
			name: "pause success",
			args: args{
				id:         expID,
				callerRole: models.UserRoleAdmin,
				callerID:   callerID,
				action:     models.ActionPause,
				comment:    &comment,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusRunning}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.EXPECT().LogExperimentAction(mock.Anything, expID, callerID, string(models.ActionPause), &comment).Return(nil)
				d.repo.EXPECT().UpdateExperimentStatus(mock.Anything, expID, models.ExperimentStatusPaused).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusPaused}, nil)
			},
			want:    &models.Experiment{ID: expID, Status: models.ExperimentStatusPaused},
			wantErr: false,
		},
		{
			name: "finish success",
			args: args{
				id:         expID,
				callerRole: models.UserRoleAdmin,
				callerID:   callerID,
				action:     models.ActionFinish,
				comment:    &comment,
				result:     &models.ExperimentResult{Type: "ROLLOUT", WinnerVariantID: &winnerID},
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, FlagKey: "key", Status: models.ExperimentStatusRunning}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.EXPECT().LogExperimentAction(mock.Anything, expID, callerID, string(models.ActionFinish), &comment).Return(nil)
				d.repo.EXPECT().FinishExperiment(mock.Anything, expID, models.ExperimentResult{Type: "ROLLOUT", WinnerVariantID: &winnerID}, comment).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusFinished}, nil)
				d.repo.EXPECT().GetVariant(mock.Anything, winnerID).Return(&models.Variant{Value: "val"}, nil)
				d.flagsService.EXPECT().UpdateDefaultValue(mock.Anything, "key", "val").Return(nil)
				d.notificationService.EXPECT().Enqueue(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
				d.learningsService.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
			},
			want:    &models.Experiment{ID: expID, Status: models.ExperimentStatusFinished},
			wantErr: false,
		},
		{
			name: "archive success",
			args: args{
				id:         expID,
				callerRole: models.UserRoleAdmin,
				callerID:   callerID,
				action:     models.ActionArchive,
				comment:    &comment,
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusFinished}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.EXPECT().LogExperimentAction(mock.Anything, expID, callerID, string(models.ActionArchive), &comment).Return(nil)
				d.repo.EXPECT().UpdateExperimentStatus(mock.Anything, expID, models.ExperimentStatusArchived).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusArchived}, nil)
			},
			want:    &models.Experiment{ID: expID, Status: models.ExperimentStatusArchived},
			wantErr: false,
		},
		{
			name: "unsupported action",
			args: args{
				id:     expID,
				action: "unknown",
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID}, nil)
				d.transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
			},
			wantErr: true,
			errIs:   errorz.ErrUnsupportedAction,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			userService := newMockuserService(t)
			flagsService := newMockflagsService(t)
			notificationService := newMocknotificationService(t)
			learningsService := newMocklearningsService(t)
			transactor := newMocktransactor(t)
			s := New(repo, userService, flagsService, notificationService, learningsService, transactor)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService, flagsService: flagsService, notificationService: notificationService, learningsService: learningsService, transactor: transactor})
			}
			got, err := s.UpdateExperimentStatus(context.Background(), tt.args.id, tt.args.callerRole, tt.args.callerID, tt.args.action, tt.args.comment, tt.args.result)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errIs != nil {
					assert.ErrorIs(t, err, tt.errIs)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
