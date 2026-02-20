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
		{
			name: "get flag error",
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
				d.flagsService.EXPECT().GetFlag(mock.Anything, "key").Return(nil, errors.New("flag error"))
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
				tt.setup(deps{repo: repo, flagsService: flagsService})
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
