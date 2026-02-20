package learnings

import (
	"errors"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/transport/http/dto"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) GetByExperiment(c echo.Context, id uuid.UUID) error {
	learning, err := h.service.GetByExperiment(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, errorz.ErrLearningNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "learning not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}
	resp := v1.LearningDetails{
		Comment:       &learning.Comment,
		CreatedAt:     &learning.CreatedAt,
		ExperimentId:  &learning.ExperimentID,
		Hypothesis:    &learning.Hypothesis,
		PrimaryMetric: &learning.PrimaryMetric,
		ResultType:    (*v1.LearningDetailsResultType)(&learning.ResultType),
		Tags:          &learning.Tags,
	}
	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) Search(c echo.Context, params v1.GetLearningsParams) error {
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

	var tags []string
	if params.Tags != nil {
		tags = *params.Tags
	}
	learnings, err := h.service.Search(c.Request().Context(), params.Query, tags, pageSize, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]*v1.LearningSummary, len(learnings))
	for i, l := range learnings {
		resp[i] = &v1.LearningSummary{
			ExperimentId:   &l.ExperimentID,
			ExperimentName: &l.ExperimentName,
			FlagKey:        &l.FlagKey,
			Hypothesis:     &l.Hypothesis,
			ResultType:     &l.ResultType,
			Tags:           &l.Tags,
			Comment:        &l.Comment,
		}
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetSimilar(c echo.Context, params v1.GetLearningsSimilarParams) error {
	var tags []string
	if params.Tags != nil {
		tags = *params.Tags
	}
	learnings, err := h.service.GetSimilar(c.Request().Context(), params.FlagKey, tags)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]*v1.SimilarLearning, len(learnings))
	for i, l := range learnings {
		resp[i] = &v1.SimilarLearning{
			ExperimentId:   &l.ExperimentID,
			ExperimentName: &l.ExperimentName,
			Hypothesis:     &l.Hypothesis,
			ResultType:     &l.ResultType,
		}
	}

	return c.JSON(http.StatusOK, resp)
}
