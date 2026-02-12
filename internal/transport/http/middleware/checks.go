package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func EnsureAdmin(ctx echo.Context) error {
	role, ok := ctx.Get(ContextKeyRole).(string)
	if !ok || role != "ADMIN" {
		return echo.NewHTTPError(http.StatusForbidden, "insufficient privileges")
	}
	return nil
}
