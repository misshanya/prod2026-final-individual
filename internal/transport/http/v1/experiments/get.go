package experiments

import (
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/internal/transport/http/dto"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *Handler) GetById(c echo.Context, id uuid.UUID) error {
	exp, err := h.service.GetExperiment(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, errorz.ErrExperimentNotFound) {
			return c.JSON(http.StatusNotFound, &dto.HTTPStatus{
				Code:    http.StatusNotFound,
				Message: "experiment not found",
			})
		}
		slog.Default().Error("failed to get experiment", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	return c.JSON(http.StatusOK, toV1Experiment(exp))
}

func (h *Handler) List(c echo.Context, params v1.GetExperimentsParams) error {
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

	var status *models.ExperimentStatus
	if params.Status != nil {
		s := models.ExperimentStatus(*params.Status)
		status = &s
	}

	exps, err := h.service.ListExperiments(c.Request().Context(), params.FlagKey, status, pageSize, offset)
	if err != nil {
		slog.Default().Error("failed to list experiments", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]*v1.Experiment, len(exps))
	for i, e := range exps {
		exp := e
		resp[i] = toV1Experiment(&exp)
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetExperimentVersions(c echo.Context, id uuid.UUID, params v1.GetExperimentsIdVersionsParams) error {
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

	exps, err := h.service.GetExperimentVersions(c.Request().Context(), id, pageSize, offset)
	if err != nil {
		slog.Default().Error("failed to get experiment versions", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, &dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.ErrInternalServerError.Error(),
		})
	}

	resp := make([]*v1.Experiment, len(exps))
	for i, e := range exps {
		exp := e
		resp[i] = toV1Experiment(&exp)
	}

	return c.JSON(http.StatusOK, resp)
}
