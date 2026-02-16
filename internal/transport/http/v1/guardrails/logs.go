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

func (h *Handler) ListGuardrailsLogsByExperiment(c echo.Context, experimentId uuid.UUID, params v1.GetExperimentsExperimentIdGuardrailsLogsParams) error {
	var page, pageSize int32
	if params.Page != nil {
		page = int32(*params.Page)
	} else {
		page = 1
	}
	if params.Size != nil {
		pageSize = int32(*params.Size)
	} else {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	logs, err := h.service.GetGuardrailTriggerLogs(c.Request().Context(), experimentId, pageSize, offset)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "experiment not found",
			})
		}
		slog.Default().Error("failed to list guardrails logs", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]*v1.GuardrailLog, len(logs))
	for i, e := range logs {
		resp[i] = toV1GuardrailLog(e)
	}

	return c.JSON(http.StatusOK, &resp)
}
