package notifications

import (
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/dto"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
)

func (h *Handler) ListChannels(c echo.Context, params v1.GetNotificationsChannelsParams) error {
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

	channels, err := h.service.ListChannels(c.Request().Context(), pageSize, offset)
	if err != nil {
		slog.Default().Error("failed to list notification channels", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]*v1.NotificationChannel, len(channels))
	for i, channel := range channels {
		resp[i] = toV1NotificationChannel(channel)
	}

	return c.JSON(http.StatusOK, resp)
}
