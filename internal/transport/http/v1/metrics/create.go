package metrics

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
)

func (h *Handler) Create(c echo.Context) error {
	var req v1.CreateMetricRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	m := models.Metric{
		Key:         req.Key,
		Name:        req.Name,
		EventName:   req.EventName,
		Type:        string(req.Type),
		Description: req.Description,
	}

	created, err := h.service.Create(c.Request().Context(), m)
	if err != nil {
		if errors.Is(err, errorz.ErrMetricAlreadyExists) {
			return c.JSON(http.StatusConflict, &dto.HTTPStatus{
				Code:    http.StatusConflict,
				Message: "metric with such key already exists",
			})
		}
		slog.Default().Error("error creating metric", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	return c.JSON(http.StatusCreated, toV1Metric(created))
}
