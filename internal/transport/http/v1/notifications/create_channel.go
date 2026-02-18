package notifications

import (
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
)

func (h *Handler) CreateChannel(c echo.Context) error {
	var req v1.NotificationChannelCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	ch := models.NotificationChannel{
		Name:      req.Name,
		Type:      string(req.Type),
		EventType: string(req.EventType),
		Enabled:   req.IsEnabled,
		Config:    req.Config,
	}
	channel, err := h.service.CreateChannel(c.Request().Context(), ch)
	if err != nil {
		slog.Default().Error("failed to create notification channel", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	return c.JSON(http.StatusCreated, toV1NotificationChannel(channel))
}
