package flags

import (
	"errors"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/dto"

	"github.com/labstack/echo/v4"
)

func (h *Handler) DeleteFlagsKey(c echo.Context, key string) error {
	// key is string

	err := h.service.DeleteFlag(c.Request().Context(), key)
	if err != nil {
		if errors.Is(err, errorz.ErrFlagNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "flag not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}
	return c.NoContent(http.StatusNoContent)
}
