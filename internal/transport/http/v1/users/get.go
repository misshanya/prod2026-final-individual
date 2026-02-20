package users

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/mappers"
	"prod3-2026/internal/transport/http/middleware"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/runtime/types"
)

func (h *Handler) GetExperimenter(c echo.Context, id uuid.UUID) error {
	u, err := h.service.GetExperimenter(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, errorz.ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: errorz.ErrUserNotFound.Error(),
			})
		}
		if errors.Is(err, errorz.ErrUserIsNotExperimenter) {
			return c.JSON(http.StatusBadRequest, &dto.HTTPStatus{
				Code:    http.StatusBadRequest,
				Message: errorz.ErrUserIsNotExperimenter.Error(),
			})
		}
		slog.Default().Error("failed to get experimenter", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	email := types.Email(u.Email)
	userId := u.ID
	role := v1.UserRole(u.Role)
	resp := v1.Experimenter{
		ApprovalSettings: struct {
			ApproverUserIds   *[]types.UUID `json:"approverUserIds,omitempty"`
			RequiredApprovals *int          `json:"requiredApprovals,omitempty" validate:"gte=0"`
		}{
			ApproverUserIds:   &u.Settings.Approvers,
			RequiredApprovals: &u.Settings.MinApprovals,
		},
		Email: &email,
		Id:    &userId,
		Role:  &role,
	}

	return c.JSON(http.StatusOK, &resp)
}

func (h *Handler) GetMe(c echo.Context) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	id, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, &dto.HTTPStatus{
			Code:    http.StatusUnauthorized,
			Message: "unauthorized",
		})
	}

	return h.getCommon(c, id)
}

func (h *Handler) GetUser(c echo.Context, id uuid.UUID) error {
	return h.getCommon(c, id)
}

func (h *Handler) getCommon(c echo.Context, targetUserID uuid.UUID) error {
	u, err := h.service.GetUser(c.Request().Context(), targetUserID)
	if err != nil {
		if errors.Is(err, errorz.ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "user not found",
			})
		}
		slog.Default().Error("failed to get user", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := mappers.ToV1User(u)

	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListUsers(c echo.Context, params v1.GetUsersParams) error {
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

	users, err := h.service.ListUsers(c.Request().Context(), pageSize, offset)
	if err != nil {
		slog.Default().Error("failed to list users", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]*v1.User, len(users))
	for i, u := range users {
		resp[i] = mappers.ToV1User(u)
	}

	return c.JSON(http.StatusOK, resp)
}
