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

func TestService_CreateExperiment(t *testing.T) {
	ownerID := uuid.New()
	type args struct {
		flagKey   string
		name      string
		traffic   int16
		targeting *string
		variants  []models.Variant
		ownerId   uuid.UUID
		metrics   []models.ExperimentMetricBind
	}
	type deps struct {
		repo         *mockrepo
		userService  *mockuserService
		flagsService *mockflagsService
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
				flagKey:   "key",
				name:      "experiment",
				traffic:   50,
				targeting: nil,
				variants:  []models.Variant{},
				ownerId:   ownerID,
				metrics:   nil,
			},
			setup: func(d deps) {
				d.flagsService.EXPECT().GetFlag(mock.Anything, "key").Return(&models.Flag{Datatype: models.FlagDataTypeString}, nil)
				d.repo.EXPECT().CreateExperiment(mock.Anything, "key", "experiment", int16(50), (*string)(nil), []models.Variant{}, ownerID, []models.ExperimentMetricBind(nil)).
					Return(&models.Experiment{ID: uuid.New()}, nil)
			},
			want:    &models.Experiment{},
			wantErr: false,
		},
		{
			name: "repo error",
			args: args{
				flagKey:   "key",
				name:      "experiment",
				traffic:   50,
				targeting: nil,
				variants:  []models.Variant{},
				ownerId:   ownerID,
				metrics:   nil,
			},
			setup: func(d deps) {
				d.flagsService.EXPECT().GetFlag(mock.Anything, "key").Return(&models.Flag{Datatype: models.FlagDataTypeString}, nil)
				d.repo.EXPECT().CreateExperiment(mock.Anything, "key", "experiment", int16(50), (*string)(nil), []models.Variant{}, ownerID, []models.ExperimentMetricBind(nil)).
					Return(nil, errors.New("repo error"))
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
			s := New(repo, userService, flagsService)

			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService, flagsService: flagsService})
			}

			got, err := s.CreateExperiment(context.Background(), tt.args.flagKey, tt.args.name, tt.args.traffic, tt.args.targeting, tt.args.variants, tt.args.ownerId, tt.args.metrics)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, got)
			}
		})
	}
}

func TestService_GetExperiment(t *testing.T) {
	id := uuid.New()
	type deps struct {
		repo        *mockrepo
		userService *mockuserService
	}
	tests := []struct {
		name    string
		id      uuid.UUID
		setup   func(d deps)
		want    *models.Experiment
		wantErr bool
	}{
		{
			name: "success",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, id).Return(&models.Experiment{ID: id}, nil)
			},
			want:    &models.Experiment{ID: id},
			wantErr: false,
		},
		{
			name: "error",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, id).Return(nil, errors.New("error"))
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
			s := New(repo, userService, flagsService)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService})
			}
			got, err := s.GetExperiment(context.Background(), tt.id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_ListExperiments(t *testing.T) {
	type args struct {
		flagKey *string
		status  *models.ExperimentStatus
		limit   int32
		offset  int32
	}
	type deps struct {
		repo        *mockrepo
		userService *mockuserService
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    []models.Experiment
		wantErr bool
	}{
		{
			name: "success",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().ListExperiments(mock.Anything, (*string)(nil), (*models.ExperimentStatus)(nil), int32(10), int32(0)).
					Return([]models.Experiment{}, nil)
			},
			want:    []models.Experiment{},
			wantErr: false,
		},
		{
			name: "error",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().ListExperiments(mock.Anything, (*string)(nil), (*models.ExperimentStatus)(nil), int32(10), int32(0)).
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
			s := New(repo, userService, flagsService)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService})
			}
			got, err := s.ListExperiments(context.Background(), tt.args.flagKey, tt.args.status, tt.args.limit, tt.args.offset)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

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
			s := New(repo, userService, flagsService)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService, flagsService: flagsService})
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

func TestService_AddApprover(t *testing.T) {
	expID := uuid.New()
	approverID := uuid.New()
	type deps struct {
		repo        *mockrepo
		userService *mockuserService
	}
	tests := []struct {
		name    string
		setup   func(d deps)
		wantErr bool
	}{
		{
			name: "success",
			setup: func(d deps) {
				d.userService.EXPECT().GetUser(mock.Anything, approverID).Return(&models.User{Role: models.UserRoleApprover}, nil)
				d.repo.EXPECT().AddApprover(mock.Anything, expID, approverID).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error not approver",
			setup: func(d deps) {
				d.userService.EXPECT().GetUser(mock.Anything, approverID).Return(&models.User{Role: models.UserRoleViewer}, nil)
			},
			wantErr: true,
		},
		{
			name: "error repo",
			setup: func(d deps) {
				d.userService.EXPECT().GetUser(mock.Anything, approverID).Return(&models.User{Role: models.UserRoleApprover}, nil)
				d.repo.EXPECT().AddApprover(mock.Anything, expID, approverID).Return(errors.New("error"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			userService := newMockuserService(t)
			flagsService := newMockflagsService(t)
			s := New(repo, userService, flagsService)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService})
			}
			err := s.AddApprover(context.Background(), expID, approverID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestService_SetMinApprovalsRequired(t *testing.T) {
	id := uuid.New()
	type deps struct {
		repo        *mockrepo
		userService *mockuserService
	}
	tests := []struct {
		name    string
		setup   func(d deps)
		wantErr bool
	}{
		{
			name: "success",
			setup: func(d deps) {
				d.repo.EXPECT().SetMinApprovalsRequired(mock.Anything, id, 2).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error",
			setup: func(d deps) {
				d.repo.EXPECT().SetMinApprovalsRequired(mock.Anything, id, 2).Return(errors.New("error"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			userService := newMockuserService(t)
			flagsService := newMockflagsService(t)
			s := New(repo, userService, flagsService)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService})
			}
			err := s.SetMinApprovalsRequired(context.Background(), id, 2)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestService_DeleteExperiment(t *testing.T) {
	id := uuid.New()
	type deps struct {
		repo        *mockrepo
		userService *mockuserService
	}
	tests := []struct {
		name    string
		setup   func(d deps)
		wantErr bool
	}{
		{
			name: "success",
			setup: func(d deps) {
				d.repo.EXPECT().DeleteExperiment(mock.Anything, id).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error",
			setup: func(d deps) {
				d.repo.EXPECT().DeleteExperiment(mock.Anything, id).Return(errors.New("error"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			userService := newMockuserService(t)
			flagsService := newMockflagsService(t)
			s := New(repo, userService, flagsService)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService})
			}
			err := s.DeleteExperiment(context.Background(), id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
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
		repo         *mockrepo
		userService  *mockuserService
		flagsService *mockflagsService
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
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, FlagKey: "key", Status: models.ExperimentStatusApproved}, nil)
				d.repo.EXPECT().GetActiveExperimentsCount(mock.Anything, "key").Return(int64(0), nil)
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
				d.repo.EXPECT().LogExperimentAction(mock.Anything, expID, callerID, string(models.ActionFinish), &comment).Return(nil)
				d.repo.EXPECT().FinishExperiment(mock.Anything, expID, models.ExperimentResult{Type: "ROLLOUT", WinnerVariantID: &winnerID}, comment).Return(&models.Experiment{ID: expID, Status: models.ExperimentStatusFinished}, nil)
				d.repo.EXPECT().GetVariant(mock.Anything, winnerID).Return(&models.Variant{Value: "val"}, nil)
				d.flagsService.EXPECT().UpdateDefaultValue(mock.Anything, "key", "val").Return(nil)
			},
			want:    &models.Experiment{ID: expID, Status: models.ExperimentStatusFinished},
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
			s := New(repo, userService, flagsService)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService, flagsService: flagsService})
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
