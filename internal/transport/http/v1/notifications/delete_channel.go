package notifications

import (
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/dto"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) DeleteChannel(c echo.Context, id uuid.UUID) error {
	err := h.service.DeleteChannel(c.Request().Context(), id)
	if err != nil {
		slog.Default().Error("failed to delete notification channel", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}
	return c.NoContent(http.StatusNoContent)
}
