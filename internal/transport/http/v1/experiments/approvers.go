package experiments

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) AddApprover(c echo.Context, experimenterID uuid.UUID) error {
	var req v1.AddApproverRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	err := h.service.AddApprover(c.Request().Context(), experimenterID, req.ApproverId)
	if err != nil {
		if errors.Is(err, errorz.ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "User not found",
			})
		}
		if errors.Is(err, errorz.ErrUserIsNotApprover) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: "User is not an approver",
			})
		}
		slog.Default().Error("failed to add approver", "err", err)
		return c.JSON(http.StatusInternalServerError, err)
	}

	return c.NoContent(http.StatusCreated)
}

func (h *Handler) RemoveApprover(c echo.Context, experimenterID, approverId uuid.UUID) error {
	err := h.service.RemoveApprover(c.Request().Context(), experimenterID, approverId)
	if err != nil {
		if errors.Is(err, errorz.ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "User not found",
			})
		}
		if errors.Is(err, errorz.ErrUserIsNotApprover) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: "User is not an approver",
			})
		}
		slog.Default().Error("failed to add approver", "err", err)
		return c.JSON(http.StatusInternalServerError, err)
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) SetMinApprovals(c echo.Context, id uuid.UUID) error {
	var req v1.SetMinApprovals
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	err := h.service.SetMinApprovalsRequired(c.Request().Context(), id, req.Value)
	if err != nil {
		if errors.Is(err, errorz.ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "User not found",
			})
		}
		slog.Default().Error("failed to set min approvals", "id", id, "err", err)
		return c.JSON(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
	}

	return c.NoContent(http.StatusOK)
}
