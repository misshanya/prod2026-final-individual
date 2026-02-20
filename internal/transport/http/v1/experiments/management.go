package experiments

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

func (h *Handler) Review(c echo.Context, id uuid.UUID) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	userId, _ := uuid.Parse(userIDStr)
	userRole := c.Get(string(middleware.ContextKeyRole)).(string)

	exp, err := h.service.UpdateExperimentStatus(c.Request().Context(), id, models.UserRole(userRole), userId, models.ActionSubmit, nil, nil)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "Experiment not found",
			})
		}
		if errors.Is(err, errorz.ErrForbidden) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: "Forbidden",
			})
		}
		slog.Default().Error("failed to send to review", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := toV1Experiment(exp)
	return c.JSON(http.StatusOK, &resp)
}

func (h *Handler) Approve(c echo.Context, id uuid.UUID) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	userId, _ := uuid.Parse(userIDStr)
	userRole := c.Get(string(middleware.ContextKeyRole)).(string)

	exp, err := h.service.UpdateExperimentStatus(c.Request().Context(), id, models.UserRole(userRole), userId, models.ActionApprove, nil, nil)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "Experiment not found",
			})
		}
		if errors.Is(err, errorz.ErrForbidden) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: "Forbidden",
			})
		}
		slog.Default().Error("failed to approve exp", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := toV1Experiment(exp)
	return c.JSON(http.StatusOK, &resp)
}

func (h *Handler) Reject(c echo.Context, id uuid.UUID) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	userId, _ := uuid.Parse(userIDStr)
	userRole := c.Get(string(middleware.ContextKeyRole)).(string)

	var req v1.RejectExperimentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	exp, err := h.service.UpdateExperimentStatus(c.Request().Context(), id, models.UserRole(userRole), userId, models.ActionReject, req.Comment, nil)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "Experiment not found",
			})
		}
		if errors.Is(err, errorz.ErrForbidden) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: "Forbidden",
			})
		}
		slog.Default().Error("failed to reject exp", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := toV1Experiment(exp)
	return c.JSON(http.StatusOK, &resp)
}

func (h *Handler) Start(c echo.Context, id uuid.UUID) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	userId, _ := uuid.Parse(userIDStr)
	userRole := c.Get(string(middleware.ContextKeyRole)).(string)

	exp, err := h.service.UpdateExperimentStatus(c.Request().Context(), id, models.UserRole(userRole), userId, models.ActionStart, nil, nil)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "Experiment not found",
			})
		}
		if errors.Is(err, errorz.ErrForbidden) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: "Forbidden",
			})
		}
		if errors.Is(err, errorz.ErrActiveExperimentExists) {
			return c.JSON(http.StatusConflict, &dto.HTTPStatus{
				Code:    http.StatusConflict,
				Message: "Active experiment already exists for this flag",
			})
		}
		slog.Default().Error("failed to start exp", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := toV1Experiment(exp)
	return c.JSON(http.StatusOK, &resp)
}

func (h *Handler) Pause(c echo.Context, id uuid.UUID) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	userId, _ := uuid.Parse(userIDStr)
	userRole := c.Get(string(middleware.ContextKeyRole)).(string)

	exp, err := h.service.UpdateExperimentStatus(c.Request().Context(), id, models.UserRole(userRole), userId, models.ActionPause, nil, nil)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "Experiment not found",
			})
		}
		if errors.Is(err, errorz.ErrForbidden) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: "Forbidden",
			})
		}
		slog.Default().Error("failed to pause exp", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := toV1Experiment(exp)
	return c.JSON(http.StatusOK, &resp)
}

func (h *Handler) Finish(c echo.Context, id uuid.UUID) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	userId, _ := uuid.Parse(userIDStr)
	userRole := c.Get(string(middleware.ContextKeyRole)).(string)

	var req v1.FinishRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	var tags []string
	if req.Tags != nil {
		tags = *req.Tags
	}
	result := models.ExperimentResult{
		Type:            string(req.ResultType),
		WinnerVariantID: req.WinnerVariantID,
		Hypothesis:      req.Hypothesis,
		PrimaryMetric:   req.PrimaryMetric,
		Tags:            tags,
	}

	exp, err := h.service.UpdateExperimentStatus(c.Request().Context(), id, models.UserRole(userRole), userId, models.ActionFinish, &req.Comment, &result)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "Experiment not found",
			})
		}
		if errors.Is(err, errorz.ErrExperimentVariantNotFound) {
			return c.JSON(http.StatusBadRequest, &dto.HTTPStatus{
				Code:    http.StatusBadRequest,
				Message: "Winner variant not found in experiment",
			})
		}
		if errors.Is(err, errorz.ErrForbidden) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: "Forbidden",
			})
		}
		slog.Default().Error("failed to finish exp", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := toV1Experiment(exp)
	return c.JSON(http.StatusOK, &resp)
}

func (h *Handler) Archive(c echo.Context, id uuid.UUID) error {
	userIDStr := c.Get(string(middleware.ContextKeyUserID)).(string)
	userId, _ := uuid.Parse(userIDStr)
	userRole := c.Get(string(middleware.ContextKeyRole)).(string)

	exp, err := h.service.UpdateExperimentStatus(c.Request().Context(), id, models.UserRole(userRole), userId, models.ActionArchive, nil, nil)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "Experiment not found",
			})
		}
		if errors.Is(err, errorz.ErrForbidden) {
			return c.JSON(http.StatusForbidden, &dto.HTTPStatus{
				Code:    http.StatusForbidden,
				Message: "Forbidden",
			})
		}
		slog.Default().Error("failed to archive exp", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := toV1Experiment(exp)
	return c.JSON(http.StatusOK, &resp)
}
