package users

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	openapitypes "github.com/oapi-codegen/runtime/types"
)

type service interface {
	CreateUser(ctx context.Context, email, password string, role models.UserRole) (*models.User, error)
	Login(ctx context.Context, email string, password string) (*models.User, string, error)
	GetUser(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	ListUsers(ctx context.Context, page, pageSize int32) ([]*models.User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, email, password *string, role *models.UserRole) (*models.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

func toV1User(u *models.User) *v1.User {
	email := openapitypes.Email(u.Email)
	id := u.ID
	role := v1.UserRole(u.Role)
	return &v1.User{
		Email: &email,
		Id:    &id,
		Role:  &role,
	}
}

func (h *Handler) CreateUser(c echo.Context) error {
	var req v1.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	u, err := h.service.CreateUser(c.Request().Context(), string(req.Email), req.Password, models.UserRole(req.Role))
	if err != nil {
		if errors.Is(err, errorz.ErrUserAlreadyExists) {
			return c.JSON(http.StatusConflict, err.Error())
		}
		slog.Default().Error("failed to create user", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, errorz.InternalServerError.Error())
	}

	return c.JSON(http.StatusCreated, toV1User(u))
}

func (h *Handler) Login(c echo.Context) error {
	var req v1.PostAuthLoginJSONBody
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	u, token, err := h.service.Login(c.Request().Context(), string(req.Email), req.Password)
	if err != nil {
		if errors.Is(err, errorz.ErrInvalidCredentials) || errors.Is(err, errorz.ErrUserNotFound) {
			return c.JSON(http.StatusUnauthorized, errorz.ErrInvalidCredentials.Error())
		}
		slog.Default().Error("failed to login", "err", err.Error())
		return c.JSON(http.StatusInternalServerError, errorz.InternalServerError.Error())
	}

	resp := v1.AuthResponse{
		Token: &token,
		User:  toV1User(u),
	}
	return c.JSON(http.StatusOK, resp)
}
