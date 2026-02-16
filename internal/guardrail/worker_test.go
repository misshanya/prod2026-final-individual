package guardrail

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

func TestNewWorker(t *testing.T) {
	repo := newMockrepo(t)
	expRepo := newMockexpRepo(t)
	w := NewWorker(repo, expRepo, time.Second)
	assert.NotNil(t, w)
}

func TestWorker_Start(t *testing.T) {
	expID := uuid.New()
	ruleID := uuid.New()
	variantID := uuid.New()

	tests := []struct {
		name  string
		setup func(repo *mockrepo, expRepo *mockexpRepo)
	}{
		{
			name: "triggered upper bound",
			setup: func(repo *mockrepo, expRepo *mockexpRepo) {
				repo.EXPECT().GetActiveGuardrails(mock.Anything).Return([]*models.GuardRailForWorker{
					{
						GuardRail: models.GuardRail{
							ID:            ruleID,
							ExperimentID:  expID,
							MetricID:      uuid.New(),
							Threshold:     0.5,
							ThresholdType: "upper",
							WindowSeconds: 3600,
						},
						EventName:  "event",
						MetricType: "binomial",
					},
				}, nil).Maybe()

				expRepo.EXPECT().GetVariantStats(mock.Anything, expID, "event", mock.Anything, mock.Anything).Return([]models.VariantStat{
					{
						VariantID:   variantID,
						Impressions: 100,
						Conversions: 60, // 0.6 > 0.5
					},
				}, nil).Maybe()

				expRepo.EXPECT().GetExperiment(mock.Anything, expID).Return(&models.Experiment{ID: expID}, nil).Maybe()
				expRepo.EXPECT().UpdateExperimentStatus(mock.Anything, expID, models.ExperimentStatusPaused).Return(&models.Experiment{ID: expID}, nil).Maybe()
				repo.EXPECT().LogGuardrailTrigger(mock.Anything, mock.Anything).Return(nil).Maybe()
			},
		},
		{
			name: "not triggered",
			setup: func(repo *mockrepo, expRepo *mockexpRepo) {
				repo.EXPECT().GetActiveGuardrails(mock.Anything).Return([]*models.GuardRailForWorker{
					{
						GuardRail: models.GuardRail{
							ID:            ruleID,
							ExperimentID:  expID,
							MetricID:      uuid.New(),
							Threshold:     0.8,
							ThresholdType: "upper",
							WindowSeconds: 3600,
						},
						EventName:  "event",
						MetricType: "binomial",
					},
				}, nil).Maybe()

				expRepo.EXPECT().GetVariantStats(mock.Anything, expID, "event", mock.Anything, mock.Anything).Return([]models.VariantStat{
					{
						VariantID:   variantID,
						Impressions: 100,
						Conversions: 60, // 0.6 < 0.8
					},
				}, nil).Maybe()
			},
		},
		{
			name: "error getting rules",
			setup: func(repo *mockrepo, expRepo *mockexpRepo) {
				repo.EXPECT().GetActiveGuardrails(mock.Anything).Return(nil, errors.New("error")).Maybe()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			expRepo := newMockexpRepo(t)
			tt.setup(repo, expRepo)

			w := NewWorker(repo, expRepo, time.Millisecond)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()

			w.Start(ctx)
		})
	}
}
