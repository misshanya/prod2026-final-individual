package users

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
)

func (h *Handler) Login(c echo.Context) error {
	var req v1.PostAuthLoginJSONBody
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	u, token, err := h.service.Login(c.Request().Context(), string(req.Email), req.Password)
	if err != nil {
		if errors.Is(err, errorz.ErrInvalidCredentials) || errors.Is(err, errorz.ErrUserNotFound) {
			return c.JSON(http.StatusUnauthorized, errorz.ErrInvalidCredentials.Error())
		}
		slog.Default().Error("failed to login", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
	}

	resp := v1.AuthResponse{
		Token: &token,
		User:  mappers.ToV1User(u),
	}
	return c.JSON(http.StatusOK, resp)
}
