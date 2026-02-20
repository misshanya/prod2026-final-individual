package metrics

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/dto"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) Get(c echo.Context, id uuid.UUID) error {
	metric, err := h.service.Get(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, errorz.ErrMetricNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "metric not found",
			})
		}
		slog.Default().Error("error getting metric", "id", id, "error", err)
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}
	return c.JSON(http.StatusOK, toV1Metric(metric))
}

func (h *Handler) List(c echo.Context, params v1.GetMetricsParams) error {
	var page, pageSize int32
	if params.Page != nil {
		if *params.Page <= 0 {
			return c.JSON(http.StatusBadRequest, &dto.HTTPStatus{
				Code:    http.StatusBadRequest,
				Message: "page must ge gte 1",
			})
		}
		page = int32(*params.Page)
	} else {
		page = 1
	}
	if params.Size != nil {
		if *params.Size <= 0 || *params.Size > 100 {
			return c.JSON(http.StatusBadRequest, &dto.HTTPStatus{
				Code:    http.StatusBadRequest,
				Message: "size must be between 1 and 100",
			})
		}
		pageSize = int32(*params.Size)
	} else {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	metrics, err := h.service.List(c.Request().Context(), pageSize, offset)
	if err != nil {
		slog.Default().Error("error listing metrics", "error", err)
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]*v1.Metric, len(metrics))
	for i, m := range metrics {
		resp[i] = toV1Metric(m)
	}

	return c.JSON(http.StatusOK, resp)
}
