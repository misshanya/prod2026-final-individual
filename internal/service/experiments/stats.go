package experiments

import (
	"context"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"time"

	"github.com/google/uuid"
)

func (s *service) GetExperimentReport(ctx context.Context, experimentId uuid.UUID, from, to time.Time, callerId uuid.UUID, callerRole models.UserRole) (*models.ExperimentReport, error) {
	exp, err := s.repo.GetExperiment(ctx, experimentId)
	if err != nil {
		return nil, err
	}
	if exp.OwnerID != callerId && callerRole != models.UserRoleAdmin {
		return nil, errorz.ErrForbidden
	}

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

		var totalStat models.VariantStat
		totalStat.VariantName = "Totals"

		var controlStat *models.VariantStat
		for j := range variantStats {
			stat := &variantStats[j]
			if stat.Impressions > 0 {
				stat.ConversionRate = float64(stat.Conversions) / float64(stat.Impressions)
			}

			if m.Type == "continuous" && stat.Conversions > 0 {
				stat.AverageValue = stat.TotalValue / float64(stat.Conversions)
			}

			if stat.IsControl {
				controlStat = stat
			}

			totalStat.Impressions += stat.Impressions
			totalStat.Conversions += stat.Conversions
			totalStat.TotalValue += stat.TotalValue
		}

		if totalStat.Impressions > 0 {
			totalStat.ConversionRate = float64(totalStat.Conversions) / float64(totalStat.Impressions)
		}
		if m.Type == "continuous" && totalStat.Conversions > 0 {
			totalStat.AverageValue = totalStat.TotalValue / float64(totalStat.Conversions)
		}

		if controlStat != nil {
			for j := range variantStats {
				stat := &variantStats[j]
				if stat.IsControl {
					continue
				}

				var controlValue, variantValue float64
				if m.Type == "continuous" {
					controlValue = controlStat.AverageValue
					variantValue = stat.AverageValue
				} else {
					controlValue = controlStat.ConversionRate
					variantValue = stat.ConversionRate
				}

				if controlValue > 0 {
					stat.Lift = (variantValue - controlValue) / controlValue
				}
			}
		}

		report.Metrics[i] = models.MetricReport{
			MetricID:     m.ID,
			MetricKey:    m.Key,
			MetricName:   m.Name,
			MetricType:   m.Type,
			IsPrimary:    m.IsPrimary,
			VariantStats: variantStats,
			TotalStats:   totalStat,
		}
	}

	return report, nil
}
