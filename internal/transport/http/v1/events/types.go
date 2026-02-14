package events

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
)

func toV1Type(t *models.EventType) *v1.EventType {
	return &v1.EventType{
		Id:          t.ID,
		Description: t.Description,
		Name:        t.Name,
		IsActive:    t.IsActive,
		CreatedAt:   t.CreatedAt,
	}
}

func (h *Handler) CreateNewType(c echo.Context) error {
	var req v1.EventTypeCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	t := &models.EventType{
		Name:        req.Name,
		Description: req.Description,
	}
	t, err := h.service.CreateNewType(c.Request().Context(), *t)
	if err != nil {
		if errors.Is(err, errorz.ErrEventTypeAlreadyExists) {
			return c.JSON(http.StatusConflict, &dto.HTTPStatus{
				Code:    http.StatusConflict,
				Message: errorz.ErrEventTypeAlreadyExists.Error(),
			})
		}
		slog.Default().Error("failed to create new event type", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	return c.JSON(http.StatusCreated, toV1Type(t))
}

func (h *Handler) ListTypes(c echo.Context, params v1.GetEventsTypesParams) error {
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

	types, err := h.service.ListEventTypes(c.Request().Context(), pageSize, offset)
	if err != nil {
		slog.Default().Error("failed to list event types", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]v1.EventType, len(types))
	for i, t := range types {
		resp[i] = *toV1Type(t)
	}
	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) DeleteType(c echo.Context, name string) error {
	err := h.service.DeleteEventType(c.Request().Context(), name)
	if err != nil {
		slog.Default().Error("failed to delete event type", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}
	return c.NoContent(http.StatusNoContent)
}
