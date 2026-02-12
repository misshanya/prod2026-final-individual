package flags

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/dto"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
)

func (h *Handler) PatchFlagsKey(c echo.Context, key string) error {
	var req v1.PatchFlagsKeyJSONRequestBody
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

	existingFlag, err := h.service.GetFlag(c.Request().Context(), key)
	if err != nil {
		if errors.Is(err, errorz.ErrFlagNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "flag not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
	}

	var defaultValueStr *string
	if req.DefaultValue != nil {
		vType := mappers.ToV1ValueType(existingFlag.Datatype)
		s, err := mappers.ExtractFlagValueToString(*req.DefaultValue, vType)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid default value for the flag type"})
		}
		defaultValueStr = &s
	}

	updatedFlag, err := h.service.UpdateFlag(c.Request().Context(), key, defaultValueStr, nil)
	if err != nil {
		if errors.Is(err, errorz.ErrFlagNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "flag not found",
			})
		}
		slog.Default().Error("failed to update flag", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
	}

	return c.JSON(http.StatusOK, mappers.ToV1Flag(updatedFlag))
}
