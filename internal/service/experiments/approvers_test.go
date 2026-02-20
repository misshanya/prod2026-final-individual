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
		errIs   error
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
			name: "error user service",
			setup: func(d deps) {
				d.userService.EXPECT().GetUser(mock.Anything, approverID).Return(nil, errors.New("some error"))
			},
			wantErr: true,
		},
		{
			name: "error not approver",
			setup: func(d deps) {
				d.userService.EXPECT().GetUser(mock.Anything, approverID).Return(&models.User{Role: models.UserRoleViewer}, nil)
			},
			wantErr: true,
			errIs:   errorz.ErrUserIsNotApprover,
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
			notificationService := newMocknotificationService(t)
			learningsService := newMocklearningsService(t)
			transactor := newMocktransactor(t)
			s := New(repo, userService, flagsService, notificationService, learningsService, transactor)
			if tt.setup != nil {
				tt.setup(deps{repo: repo, userService: userService})
			}
			err := s.AddApprover(context.Background(), expID, approverID)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errIs != nil {
					assert.ErrorIs(t, err, tt.errIs)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestService_SetMinApprovalsRequired(t *testing.T) {
	id := uuid.New()
	type deps struct {
		repo *mockrepo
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
			notificationService := newMocknotificationService(t)
			learningsService := newMocklearningsService(t)
			transactor := newMocktransactor(t)
			s := New(repo, userService, flagsService, notificationService, learningsService, transactor)
			if tt.setup != nil {
				tt.setup(deps{repo: repo})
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

func TestService_RemoveApprover(t *testing.T) {
	expID := uuid.New()
	approverID := uuid.New()
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		setup   func(d deps)
		wantErr bool
	}{
		{
			name: "success",
			setup: func(d deps) {
				d.repo.EXPECT().RemoveApprover(mock.Anything, expID, approverID).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error",
			setup: func(d deps) {
				d.repo.EXPECT().RemoveApprover(mock.Anything, expID, approverID).Return(errors.New("error"))
			},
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
				tt.setup(deps{repo: repo})
			}
			err := s.RemoveApprover(context.Background(), expID, approverID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
