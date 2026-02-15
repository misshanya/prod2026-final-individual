package experiments

import (
	"context"
	"prod3-2026/internal/models"
	"time"

	"github.com/google/uuid"
)

func (s *service) GetExperimentReport(ctx context.Context, experimentId uuid.UUID, from, to time.Time) (*models.ExperimentReport, error) {
	metrics, err := s.repo.GetMetricsDefs(ctx, experimentId)
	if err != nil {
		return nil, err
	}

	report := &models.ExperimentReport{
		ExperimentID: experimentId,
		Metrics:      make([]models.MetricReport, len(metrics)),
	}

	for i, m := range metrics {
		variantStats, err := s.repo.GetVariantStats(ctx, experimentId, m.EventName, from, to)
		if err != nil {
			return nil, err
		}

		for j := range variantStats {
			stat := &variantStats[j]
			if stat.Impressions > 0 {
				stat.ConversionRate = float64(stat.Conversions) / float64(stat.Impressions)
			}

			if m.Type == "continuous" && stat.Conversions > 0 {
				stat.AverageValue = stat.TotalValue / float64(stat.Conversions)
			}
		}
		report.Metrics[i] = models.MetricReport{
			MetricID:     m.ID,
			MetricKey:    m.Key,
			MetricName:   m.Name,
			MetricType:   m.Type,
			IsPrimary:    m.IsPrimary,
			VariantStats: variantStats,
		}
	}

	return report, nil
}
