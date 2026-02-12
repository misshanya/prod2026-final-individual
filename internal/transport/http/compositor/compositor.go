package compositor

import (
	"context"
	"net/http"
	"prod3-2026/internal/transport/http/middleware"
	v1 "prod3-2026/internal/transport/http/v1"
	"prod3-2026/internal/transport/http/v1/users"

	"github.com/labstack/echo/v4"
)

type readinessService interface {
	IsReady(ctx context.Context) bool
}

type Compositor struct {
	users            *users.Handler
	readinessService readinessService
}

func (c *Compositor) GetReady(ctx echo.Context) error {
	if !c.readinessService.IsReady(ctx.Request().Context()) {
		return ctx.NoContent(http.StatusServiceUnavailable)
	}
	return ctx.NoContent(http.StatusOK)
}

func New(users *users.Handler, readinessService readinessService) *Compositor {
	return &Compositor{users: users, readinessService: readinessService}
}

func (c *Compositor) GetAdminExperiments(ctx echo.Context, params v1.GetAdminExperimentsParams) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) PostAdminExperiments(ctx echo.Context) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) GetAdminExperimentsId(ctx echo.Context, id int) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) PatchAdminExperimentsId(ctx echo.Context, id int) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) PostAdminExperimentsIdStatus(ctx echo.Context, id int) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) GetAdminFlags(ctx echo.Context) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) PostAdminFlags(ctx echo.Context) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) GetAdminFlagsKey(ctx echo.Context, key string) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) PatchAdminFlagsKey(ctx echo.Context, key string) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) GetAdminReportsExperimentId(ctx echo.Context, experimentId int, params v1.GetAdminReportsExperimentIdParams) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) GetAdminUsers(ctx echo.Context) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) PostAdminUsers(ctx echo.Context) error {
	if err := middleware.EnsureAdmin(ctx); err != nil {
		return err
	}
	return c.users.CreateUser(ctx)
}

func (c *Compositor) PostAuthLogin(ctx echo.Context) error {
	return c.users.Login(ctx)
}

func (c *Compositor) GetHealth(ctx echo.Context) error {
	return ctx.String(http.StatusOK, "PROOOOOD")
}

func (c *Compositor) PostV1Decide(ctx echo.Context) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}

func (c *Compositor) PostV1Events(ctx echo.Context) error {
	//TODO implement me
	return ctx.NoContent(http.StatusNotImplemented)
}
