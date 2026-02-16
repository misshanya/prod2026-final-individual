package guardrails

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) Create(c echo.Context, expId uuid.UUID) error {
	var req v1.CreateGuardrailRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	gr := models.GuardRail{
		ExperimentID:  expId,
		MetricID:      req.MetricId,
		Threshold:     req.Threshold,
		ThresholdType: string(req.ThresholdType),
		WindowSeconds: req.WindowSeconds,
		Action:        string(req.Action),
	}

	created, err := h.service.Create(c.Request().Context(), gr)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) || errors.Is(err, errorz.ErrMetricNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: err.Error(),
			})
		}
		slog.Default().Error("failed to create guardrail", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	return c.JSON(http.StatusCreated, toV1Guardrail(created))
}
