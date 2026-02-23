package decision

import (
	"net/http"
	"prod3-2026/internal/engine"
	"prod3-2026/internal/jwt"
	"prod3-2026/internal/transport/http/mappers"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	engine     *engine.Engine
	validator  *validator.Validate
	jwtManager *jwt.Manager
}

func New(engine *engine.Engine, jwtManager *jwt.Manager) *Handler {
	return &Handler{
		engine:     engine,
		validator:  validator.New(),
		jwtManager: jwtManager,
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

	resp := v1.DecideResponse{}

	var errs []v1.DecisionError

	for _, flagKey := range req.Flags {
		value, datatype, variantId, variantName, expID, err := h.engine.Resolve(req.SubjectKey, flagKey, req.SubjectAttributes)
		if err != nil {
			errs = append(errs, v1.DecisionError{
				Flag:    flagKey,
				Message: err.Error(),
			})
			continue
		}
		decID := uuid.New()
		decisionToken, err := h.jwtManager.GenerateDecisionID(decID, value, datatype, variantId, variantName, expID, req.SubjectKey)
		if err != nil {
			errs = append(errs, v1.DecisionError{
				Flag:    flagKey,
				Message: "failed to generate decision ID",
			})
		}
		fv, _ := mappers.ToFlagValue(value, *datatype)
		decision := v1.Decision{
			DecisionToken: decisionToken,
			Value:         fv,
		}

		resp.Decisions = append(resp.Decisions, decision)
	}

	if len(errs) > 0 {
		resp.Errors = &errs
		return c.JSON(http.StatusMultiStatus, resp)
	}

	return c.JSON(http.StatusOK, resp)
}
