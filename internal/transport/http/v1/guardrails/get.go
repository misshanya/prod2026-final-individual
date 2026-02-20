package guardrails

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

func (h *Handler) ListGuardrailsByExperiment(c echo.Context, experimentId uuid.UUID, params v1.GetExperimentsExperimentIdGuardrailsParams) error {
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

	gds, err := h.service.ListGuardrailsByExperiment(c.Request().Context(), experimentId, pageSize, offset)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "experiment not found",
			})
		}
		slog.Default().Error("failed to list guardrails", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]*v1.Guardrail, len(gds))
	for i, e := range gds {
		resp[i] = toV1Guardrail(e)
	}

	return c.JSON(http.StatusOK, &resp)
}
