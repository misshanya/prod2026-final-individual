package users

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
)

func (h *Handler) CreateUser(c echo.Context) error {
	var req v1.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	u, err := h.service.CreateUser(c.Request().Context(), string(req.Email), req.Password, models.UserRole(req.Role))
	if err != nil {
		if errors.Is(err, errorz.ErrUserAlreadyExists) {
			return c.JSON(http.StatusConflict, err.Error())
		}
		slog.Default().Error("failed to create user", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
	}

	return c.JSON(http.StatusCreated, mappers.ToV1User(u))
}
