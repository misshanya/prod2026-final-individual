package experiments

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/middleware"
	v1 "prod3-2026/internal/transport/http/v1"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) GetReport(c echo.Context, expID uuid.UUID, params v1.GetExperimentsIdReportsParams) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	userId, _ := uuid.Parse(userIDStr)
	userRole := c.Get(string(middleware.ContextKeyRole)).(string)

	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()
	if params.From != nil {
		from = *params.From
	}
	if params.To != nil {
		to = *params.To
	}
	report, err := h.service.GetExperimentReport(c.Request().Context(), expID, from, to, userId, models.UserRole(userRole))
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "experiment not found",
			})
		}
		slog.Default().Error("failed to get experiment report", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	now := time.Now()

	respMetrics := make([]v1.MetricReport, len(report.Metrics))
	for i, m := range report.Metrics {
		varsResp := make([]v1.VariantStats, len(m.VariantStats))
		for j, v := range m.VariantStats {
			impr := int(v.Impressions)
			convr := int(v.Conversions)
			varsResp[j] = v1.VariantStats{
				VariantId:   &v.VariantID,
				VariantName: &v.VariantName,
				IsControl:   &v.IsControl,
				Impressions: &impr,
				Conversions: &convr,
				Rate:        &v.ConversionRate,
				Value:       &v.AverageValue,
				Lift:        &v.Lift,
			}
		}
		impr := int(m.TotalStats.Impressions)
		convr := int(m.TotalStats.Conversions)
		respMetrics[i] = v1.MetricReport{
			MetricKey:  &m.MetricKey,
			MetricName: &m.MetricName,
			MetricType: (*v1.MetricReportMetricType)(&m.MetricType),
			IsPrimary:  &m.IsPrimary,
			Variants:   &varsResp,
			TotalStats: &v1.VariantStats{
				Impressions: &impr,
				Conversions: &convr,
				Rate:        &m.TotalStats.ConversionRate,
				Value:       &m.TotalStats.AverageValue,
				Lift:        &m.TotalStats.Lift,
				VariantName: &m.TotalStats.VariantName,
			},
		}
	}

	resp := v1.ExperimentReport{
		ExperimentId: &report.ExperimentID,
		GeneratedAt:  &now,
		Metrics:      &respMetrics,
	}

	return c.JSON(http.StatusOK, &resp)
}
