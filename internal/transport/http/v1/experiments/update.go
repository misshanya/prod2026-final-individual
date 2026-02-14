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

func (h *Handler) Update(c echo.Context, id uuid.UUID) error {
	var req v1.UpdateExperimentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	userIDStr := c.Get(middleware.ContextKeyUserID).(string)
	userId, _ := uuid.Parse(userIDStr)
	userRole := c.Get(middleware.ContextKeyRole).(string)

	var variants *[]models.Variant
	if req.Variants != nil {
		var weightSum int
		vars := make([]models.Variant, len(*req.Variants))
		for i, v := range *req.Variants {
			val := extractFlagValue(v.Value)
			isControl := false
			if v.IsControl != nil {
				isControl = *v.IsControl
			}
			vars[i] = models.Variant{
				Name:      v.Name,
				Value:     val,
				Weight:    int16(v.Weight),
				IsControl: isControl,
			}
			weightSum += v.Weight
		}

		// TODO: делать проверку потом также и при сохранении потому что трафик может быть не передан
		if req.Traffic != nil {
			if weightSum != *req.Traffic {
				return c.JSON(http.StatusBadRequest, &dto.HTTPStatus{
					Code:    http.StatusBadRequest,
					Message: "weight sum must be traffic",
				})
			}
		}

		variants = &vars
	}
	var traffic *int16
	if req.Traffic != nil {
		t := int16(*req.Traffic)
		traffic = &t
	}
	updExp, err := h.service.UpdateExperiment(c.Request().Context(), id, req.Name, traffic, req.Targeting, variants, userId, models.UserRole(userRole))
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: errorz.ErrExperimentNotFound.Error(),
			})
		}
		if errors.Is(err, errorz.ErrInvalidTargeting) {
			return c.JSON(http.StatusUnprocessableEntity, &dto.HTTPStatus{
				Code:    http.StatusUnprocessableEntity,
				Message: "invalid targeting",
			})
		}
		if errors.Is(err, errorz.ErrInvalidValueType) {
			return c.JSON(http.StatusUnprocessableEntity, &dto.HTTPStatus{
				Code:    http.StatusUnprocessableEntity,
				Message: "invalid value type",
			})
		}
		slog.Default().Error("failed to update experiment", "error", err)
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: "failed to update experiment",
		})
	}

	resp := toV1Experiment(updExp)
	return c.JSON(http.StatusOK, resp)
}
