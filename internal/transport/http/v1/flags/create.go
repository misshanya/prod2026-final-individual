package flags

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
)

func (h *Handler) CreateFlag(c echo.Context) error {
	var req v1.CreateFlagRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	internalDataType := mappers.FromV1ValueType(req.ValueType)
	defaultValueStr, err := mappers.ExtractFlagValueToString(req.DefaultValue, req.ValueType)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid default value for the given type"})
	}

	f, err := h.service.CreateFlag(c.Request().Context(), req.Key, defaultValueStr, internalDataType)
	if err != nil {
		if errors.Is(err, errorz.ErrFlagAlreadyExists) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "flag with this key already exists"})
		}
		slog.Default().Error("failed to create flag", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
	}

	resp := mappers.ToV1Flag(f)

	return c.JSON(http.StatusCreated, resp)
}
