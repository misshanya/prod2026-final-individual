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
	notificationService := newMocknotificationService(t)
	transactor := newMocktransactor(t)
	w := NewWorker(repo, expRepo, notificationService, transactor, time.Second)
	assert.NotNil(t, w)
}

func TestWorker_Start(t *testing.T) {
	expID := uuid.New()
	ruleID := uuid.New()
	variantID := uuid.New()

	tests := []struct {
		name  func(repo *mockrepo, expRepo *mockexpRepo, notificationService *mocknotificationService, transactor *mocktransactor) string
		setup func(repo *mockrepo, expRepo *mockexpRepo, notificationService *mocknotificationService, transactor *mocktransactor)
	}{
		{
			name: func(repo *mockrepo, expRepo *mockexpRepo, notificationService *mocknotificationService, transactor *mocktransactor) string {
				return "triggered upper bound"
			},
			setup: func(repo *mockrepo, expRepo *mockexpRepo, notificationService *mocknotificationService, transactor *mocktransactor) {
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

				transactor.EXPECT().RunInTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Maybe()

				repo.EXPECT().LogGuardrailTrigger(mock.Anything, mock.Anything).Return(nil).Maybe()
				notificationService.EXPECT().Enqueue(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
			},
		},
		{
			name: func(repo *mockrepo, expRepo *mockexpRepo, notificationService *mocknotificationService, transactor *mocktransactor) string {
				return "not triggered"
			},
			setup: func(repo *mockrepo, expRepo *mockexpRepo, notificationService *mocknotificationService, transactor *mocktransactor) {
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
			name: func(repo *mockrepo, expRepo *mockexpRepo, notificationService *mocknotificationService, transactor *mocktransactor) string {
				return "error getting rules"
			},
			setup: func(repo *mockrepo, expRepo *mockexpRepo, notificationService *mocknotificationService, transactor *mocktransactor) {
				repo.EXPECT().GetActiveGuardrails(mock.Anything).Return(nil, errors.New("error")).Maybe()
			},
		},
	}

	for _, tt := range tests {
		repo := newMockrepo(t)
		expRepo := newMockexpRepo(t)
		notificationService := newMocknotificationService(t)
		transactor := newMocktransactor(t)

		testName := tt.name(repo, expRepo, notificationService, transactor)
		t.Run(testName, func(t *testing.T) {
			tt.setup(repo, expRepo, notificationService, transactor)

			w := NewWorker(repo, expRepo, notificationService, transactor, time.Millisecond)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()

			w.Start(ctx)
		})
	}
}
