package events

import (
	"errors"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) SendEvent(c echo.Context) error {
	var req v1.EventBatch
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	var errs []v1.EventBatchError
	accepted := 0
	rejected := 0
	duplicates := 0
	ids := make(map[uuid.UUID]interface{})
	for _, e := range req.Events {
		if err := h.validator.StructCtx(c.Request().Context(), &e); err != nil {
			// собираем валидационную ошибку
			rejected++
			errs = append(errs, v1.EventBatchError{
				DecisionToken: e.DecisionToken,
				Name:          e.EventName,
				Message:       err.Error(),
			})
			continue
		}

		decID, _, _, variantId, _, expID, sub, err := h.jwtManager.ParseDecisionID(e.DecisionToken)
		if err != nil {
			rejected++
			errs = append(errs, v1.EventBatchError{
				DecisionToken: e.DecisionToken,
				Name:          e.EventName,
				Message:       "invalid decision ID",
			})
			continue
		}

		// отдельно отправляем exposure
		if e.EventName == "exposure" {
			event := models.ExposureEvent{
				DecisionID:   decID,
				SubjectKey:   sub,
				ExperimentID: expID,
				VariantID:    variantId,
				Metadata:     e.Metadata,
			}
			err := h.service.SendExposureEvent(c.Request().Context(), event)
			if err != nil {
				rejected++
				if errors.Is(err, errorz.ErrExperimentVariantNotFound) || errors.Is(err, errorz.ErrExperimentNotFound) {
					errs = append(errs, v1.EventBatchError{
						DecisionToken: e.DecisionToken,
						Name:          e.EventName,
						Message:       err.Error(),
					})
					continue
				}
				errs = append(errs, v1.EventBatchError{
					DecisionToken: e.DecisionToken,
					Name:          e.EventName,
					Message:       errorz.ErrInternalServerError.Error(),
				})
				continue
			}
			accepted++
			continue
		}

		if e.Id == nil {
			rejected++
			errs = append(errs, v1.EventBatchError{
				DecisionToken: e.DecisionToken,
				Name:          e.EventName,
				Message:       "id is required if custom event",
			})
			continue
		}
		if _, exists := ids[*e.Id]; exists {
			duplicates++
			continue
		}
		ids[*e.Id] = struct{}{}
		event := models.CustomEvent{
			ID:         *e.Id,
			EventName:  e.EventName,
			DecisionID: decID,
			SubjectKey: sub,
			Metadata:   e.Metadata,
			Value:      e.Value,
		}
		err = h.service.SendCustomEvent(c.Request().Context(), event)
		if err != nil {
			rejected++
			if errors.Is(err, errorz.ErrUnknownEventType) {
				errs = append(errs, v1.EventBatchError{
					DecisionToken: e.DecisionToken,
					Name:          e.EventName,
					Message:       err.Error(),
				})
				continue
			}
			errs = append(errs, v1.EventBatchError{
				DecisionToken: e.DecisionToken,
				Name:          e.EventName,
				Message:       errorz.ErrInternalServerError.Error(),
			})
			continue
		}
		accepted++
	}

	if len(errs) > 0 {
		resp := v1.EventBatchResponse{
			Errors:     &errs,
			Accepted:   &accepted,
			Rejected:   &rejected,
			Duplicates: &duplicates,
		}
		return c.JSON(http.StatusMultiStatus, resp)
	}

	return c.NoContent(http.StatusAccepted)
}
