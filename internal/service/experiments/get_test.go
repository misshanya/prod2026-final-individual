package experiments

import (
	"context"
	"errors"
	"testing"

	"prod3-2026/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_GetExperiment(t *testing.T) {
	id := uuid.New()
	type deps struct {
		repo *mockrepo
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
				d.repo.EXPECT().GetMetricsDefs(mock.Anything, id).Return([]models.MetricDef{}, nil)
			},
			want:    &models.Experiment{ID: id, Metrics: &[]models.MetricDef{}},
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
			notificationService := newMocknotificationService(t)
			learningsService := newMocklearningsService(t)
			transactor := newMocktransactor(t)
			s := New(repo, userService, flagsService, notificationService, learningsService, transactor)
			if tt.setup != nil {
				tt.setup(deps{repo: repo})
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
		repo *mockrepo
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
			notificationService := newMocknotificationService(t)
			learningsService := newMocklearningsService(t)
			transactor := newMocktransactor(t)
			s := New(repo, userService, flagsService, notificationService, learningsService, transactor)
			if tt.setup != nil {
				tt.setup(deps{repo: repo})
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
