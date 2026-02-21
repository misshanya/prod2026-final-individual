package guardrail

import (
	"context"
	"fmt"
	"log/slog"
	"prod3-2026/internal/models"
	"sync"
	"time"

	"github.com/google/uuid"
)

type transactor interface {
	RunInTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type repo interface {
	GetActiveGuardrails(ctx context.Context) ([]*models.GuardRailForWorker, error)
	LogGuardrailTrigger(ctx context.Context, log models.GuardRailTriggerLog) error
}

type notificationService interface {
	Enqueue(ctx context.Context, notification models.Notification, fingerprint string, throttlingSecs float64) error
}

type expRepo interface {
	GetVariantStats(ctx context.Context, expID uuid.UUID, metricName string, from, to time.Time) ([]models.VariantStat, error)
	UpdateExperimentStatus(ctx context.Context, id uuid.UUID, status models.ExperimentStatus) (*models.Experiment, error)
	GetExperiment(ctx context.Context, id uuid.UUID) (*models.Experiment, error)
}

type Worker struct {
	repo                repo
	expRepo             expRepo
	notificationService notificationService
	transactor          transactor
	ticker              *time.Ticker
	wg                  sync.WaitGroup
}

func NewWorker(repo repo, expRepo expRepo, notificationService notificationService, transactor transactor, interval time.Duration) *Worker {
	return &Worker{
		repo:                repo,
		expRepo:             expRepo,
		notificationService: notificationService,
		transactor:          transactor,
		ticker:              time.NewTicker(interval),
	}
}

func (w *Worker) Start(ctx context.Context) {
	w.wg.Add(1)
	defer w.wg.Done()

	for {
		select {
		case <-ctx.Done():
			w.ticker.Stop()
			return
		case <-w.ticker.C:
			rules, err := w.repo.GetActiveGuardrails(ctx)
			if err != nil {
				slog.Default().Error("error getting active guardrails", "error", err)
				continue
			}

			for _, rule := range rules {
				stats, err := w.expRepo.GetVariantStats(ctx, rule.ExperimentID, rule.EventName, time.Now().Add(-time.Duration(rule.WindowSeconds)*time.Second), time.Now())
				if err != nil {
					slog.Default().Error("error getting variant stats for guardrail", "error", err, "guardrail_id", rule.ID)
					continue
				}

				for _, stat := range stats {
					var metricValue float64
					if rule.MetricType == "binomial" && stat.Impressions > 0 {
						metricValue = float64(stat.Conversions) / float64(stat.Impressions)
					} else if rule.MetricType == "continuous" && stat.Conversions > 0 {
						metricValue = stat.TotalValue / float64(stat.Conversions)
					}

					triggered := false
					if rule.ThresholdType == "upper" && metricValue > rule.Threshold {
						triggered = true
					} else if rule.ThresholdType == "lower" && metricValue < rule.Threshold {
						triggered = true
					}

					if triggered {
						slog.Default().Info("guardrail triggered", "guardrail_id", rule.ID, "experiment_id", rule.ExperimentID, "variant_id", stat.VariantID, "metric_value", metricValue)
						exp, err := w.expRepo.GetExperiment(ctx, rule.ExperimentID)
						if err != nil {
							slog.Default().Error("error getting experiment for guardrail trigger", "error", err, "experiment_id", rule.ExperimentID)
							continue
						}
						_, err = w.expRepo.UpdateExperimentStatus(ctx, exp.ID, models.ExperimentStatusPaused)
						if err != nil {
							slog.Default().Error("error updating experiment status due to guardrail trigger", "error", err, "experiment_id", rule.ExperimentID)
							continue
						}

						err = w.transactor.RunInTx(ctx, func(txCtx context.Context) error {
							if err := w.repo.LogGuardrailTrigger(txCtx, models.GuardRailTriggerLog{
								GuardRailID:    rule.ID,
								ExperimentID:   rule.ExperimentID,
								MetricValue:    metricValue,
								ThresholdValue: rule.Threshold,
							}); err != nil {
								slog.Default().Error("error logging guardrail trigger", "error", err, "guardrail_id", rule.ID, "experiment_id", rule.ExperimentID)
								return err
							}

							if err := w.notificationService.Enqueue(txCtx, models.Notification{
								EventType: "guardrail_triggered",
								Payload:   fmt.Sprintf("Guardrail %s триггернулся!", rule.ID.String()),
							},
								fmt.Sprintf("guardrail_triggered_%s", rule.ID.String()), 600,
							); err != nil {
								slog.Default().Error("error enqueuing guardrail trigger notification", "err", err.Error(), "guardrail_id", rule.ID, "experiment_id", rule.ExperimentID)
								return err
							}

							return nil
						})
						if err != nil {
							slog.Default().Error("error handling guardrail trigger transaction", "err", err.Error(), "guardrail_id", rule.ID, "experiment_id", rule.ExperimentID)
							continue
						}

						break
					}
				}
			}
		}
	}
}

func (w *Worker) Stop() {
	w.wg.Wait()
}
