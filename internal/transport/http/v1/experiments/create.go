package experiments

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/mappers"
	"prod3-2026/internal/transport/http/middleware"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) Create(c echo.Context) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	id, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, &dto.HTTPStatus{
			Code:    http.StatusUnauthorized,
			Message: "unauthorized",
		})
	}

	var req v1.CreateExperimentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	var weightSum int
	var isControlExists bool
	variants := make([]models.Variant, len(req.Variants))
	for i, v := range req.Variants {
		val := extractFlagValue(v.Value)
		isControl := false
		if v.IsControl != nil {
			isControl = *v.IsControl
		}
		if isControl && isControlExists {
			return c.JSON(http.StatusBadRequest, &dto.HTTPStatus{
				Code:    http.StatusBadRequest,
				Message: "only one control variant allowed",
			})
		}
		variants[i] = models.Variant{
			Name:      v.Name,
			Value:     val,
			Weight:    int16(v.Weight),
			IsControl: isControl,
		}
		weightSum += v.Weight
		if isControl {
			isControlExists = true
		}
	}
	if !isControlExists {
		return c.JSON(http.StatusBadRequest, &dto.HTTPStatus{
			Code:    http.StatusBadRequest,
			Message: "control variant is required",
		})
	}

	if weightSum != req.Traffic {
		return c.JSON(http.StatusBadRequest, &dto.HTTPStatus{
			Code:    http.StatusBadRequest,
			Message: "weight sum must be traffic",
		})
	}

	metrics := make([]models.ExperimentMetricBind, len(req.Metrics))
	for i, m := range req.Metrics {
		metrics[i] = models.ExperimentMetricBind{
			MetricID:  m.Id,
			IsPrimary: m.IsPrimary,
		}
	}

	exp, err := h.service.CreateExperiment(c.Request().Context(), req.FlagKey, req.Name, int16(req.Traffic), req.Targeting, variants, id, metrics)
	if err != nil {
		if errors.Is(err, errorz.ErrFlagNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "flag not found",
			})
		}
		if errors.Is(err, errorz.ErrInvalidTargeting) {
			return c.JSON(http.StatusUnprocessableEntity, &dto.HTTPStatus{
				Code:    http.StatusUnprocessableEntity,
				Message: "invalid targeting",
			})
		}
		if errors.Is(err, errorz.ErrInvalidValueType) {
			return c.JSON(http.StatusUnprocessableEntity, &dto.HTTPStatus{
				Code:    http.StatusUnprocessableEntity,
				Message: "invalid value type",
			})
		}
		if errors.Is(err, errorz.ErrMetricNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "one or more metrics not found",
			})
		}
		slog.Default().Error("failed to create experiment", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := toV1Experiment(exp)
	resp.Metrics = &req.Metrics

	return c.JSON(http.StatusCreated, resp)
}
