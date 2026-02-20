package experiments

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_DeleteExperiment(t *testing.T) {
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
			notificationService := newMocknotificationService(t)
			learningsService := newMocklearningsService(t)
			transactor := newMocktransactor(t)
			s := New(repo, userService, flagsService, notificationService, learningsService, transactor)
			if tt.setup != nil {
				tt.setup(deps{repo: repo})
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
