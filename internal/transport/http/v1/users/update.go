package users

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/mappers"
	"prod3-2026/internal/transport/http/middleware"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) UpdateMe(c echo.Context) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	id, _ := uuid.Parse(userIDStr)
	return h.updateCommon(c, id)
}

func (h *Handler) UpdateUser(c echo.Context, id uuid.UUID) error {
	return h.updateCommon(c, id)
}

func (h *Handler) updateCommon(c echo.Context, targetUserID uuid.UUID) error {
	requesterRole := c.Get(string(middleware.ContextKeyRole)).(string)

	var req v1.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &dto.HTTPStatus{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	email := string(req.Email)
	u, err := h.service.UpdateUser(c.Request().Context(), targetUserID, &email, &req.Password, (*models.UserRole)(req.Role), models.UserRole(requesterRole))
	if err != nil {
		if errors.Is(err, errorz.ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: errorz.ErrUserNotFound.Error(),
			})
		}
		if errors.Is(err, errorz.ErrUserAlreadyExists) {
			return c.JSON(http.StatusConflict, &dto.HTTPStatus{
				Code:    http.StatusConflict,
				Message: "user with this email already exists",
			})
		}
		if errors.Is(err, errorz.ErrForbidden) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: errorz.ErrForbidden.Error(),
			})
		}
		slog.Default().Error("failed to update user", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	return c.JSON(http.StatusOK, mappers.ToV1User(u))
}
