package decision

import (
	"net/http"
	"prod3-2026/internal/engine"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	engine    *engine.Engine
	validator *validator.Validate
}

func New(engine *engine.Engine) *Handler {
	return &Handler{
		engine:    engine,
		validator: validator.New(),
	}
}

func (h *Handler) Decide(c echo.Context) error {
	var req v1.DecideRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	if err := h.validator.StructCtx(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{
			"errors": mappers.MapValidationErrors(err),
		})
	}

	resp := v1.DecideResponse{
		Decisions: make(map[string]v1.Decision),
	}

	var errs []v1.DecisionError

	for _, flagKey := range req.Flags {
		value, variantId, variantName, expID, err := h.engine.Resolve(req.SubjectKey, flagKey, req.SubjectAttributes)
		if err != nil {
			errs = append(errs, v1.DecisionError{
				Flag:    flagKey,
				Message: err.Error(),
			})
			continue
		}
		decisionID := uuid.New()
		decision := v1.Decision{
			DecisionId: decisionID,
			Value:      parseValue(value),
		}
		if expID != nil {
			idStr := expID.String()
			decision.ExperimentKey = &idStr
		}
		if variantId != uuid.Nil {
			idStr := variantId.String()
			decision.VariantId = &idStr
		}
		if variantName != "" {
			decision.Variant = &variantName
		}

		resp.Decisions[decisionID.String()] = decision
	}

	if len(errs) > 0 {
		resp.Errors = &errs
		return c.JSON(http.StatusMultiStatus, resp)
	}

	return c.JSON(http.StatusOK, resp)
}

func parseValue(v string) v1.FlagValue {
	fv, _ := mappers.ToFlagValue(v, "string") // TODO: не считать все строкой
	return fv
}
