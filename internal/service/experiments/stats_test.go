package experiments

import (
	"context"
	"errors"
	"testing"
	"time"

	"prod3-2026/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_GetExperimentReport(t *testing.T) {
	expID := uuid.New()
	callerID := uuid.New()
	ownerID := callerID
	metricID := uuid.New()
	from := time.Now().Add(-24 * time.Hour)
	to := time.Now()

	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		setup   func(d deps)
		want    *models.ExperimentReport
		wantErr bool
	}{
		{
			name: "success",
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, OwnerID: ownerID}, nil)
				d.repo.EXPECT().GetMetricsDefs(mock.Anything, expID).Return([]models.MetricDef{
					{ID: metricID, Key: "key", Name: "name", Type: "binomial", IsPrimary: true, EventName: "event"},
				}, nil)
				d.repo.EXPECT().GetVariantStats(mock.Anything, expID, "event", from, to).Return([]models.VariantStat{
					{IsControl: true, Impressions: 100, Conversions: 10},
					{IsControl: false, Impressions: 100, Conversions: 20},
				}, nil)
			},
			want: &models.ExperimentReport{
				ExperimentID: expID,
				Metrics: []models.MetricReport{
					{
						MetricID:   metricID,
						MetricKey:  "key",
						MetricName: "name",
						MetricType: "binomial",
						IsPrimary:  true,
						VariantStats: []models.VariantStat{
							{IsControl: true, Impressions: 100, Conversions: 10, ConversionRate: 0.1},
							{IsControl: false, Impressions: 100, Conversions: 20, ConversionRate: 0.2, Lift: 1.0},
						},
						TotalStats: models.VariantStat{
							VariantName:    "Totals",
							Impressions:    200,
							Conversions:    30,
							ConversionRate: 0.15,
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "metrics error",
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, OwnerID: ownerID}, nil)
				d.repo.EXPECT().GetMetricsDefs(mock.Anything, expID).Return(nil, errors.New("error"))
			},
			wantErr: true,
		},
		{
			name: "stats error",
			setup: func(d deps) {
				d.repo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID, OwnerID: ownerID}, nil)
				d.repo.EXPECT().GetMetricsDefs(mock.Anything, expID).Return([]models.MetricDef{
					{ID: metricID, Key: "key", Name: "name", Type: "binomial", IsPrimary: true, EventName: "event"},
				}, nil)
				d.repo.EXPECT().GetVariantStats(mock.Anything, expID, "event", from, to).Return(nil, errors.New("error"))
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
			got, err := s.GetExperimentReport(context.Background(), expID, from, to, callerID, models.UserRoleExperimenter)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
