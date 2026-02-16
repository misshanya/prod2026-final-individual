package middleware

import (
	"net/http"
	"prod3-2026/internal/models"

	"github.com/labstack/echo/v4"
)

func EnsureRole(ctx echo.Context, allowed ...models.UserRole) error {
	role, ok := ctx.Get(string(ContextKeyRole)).(string)
	var isAllowed bool
	for _, allowedRole := range allowed {
		if string(allowedRole) == role {
			isAllowed = true
			break
		}
	}
	if !ok || !isAllowed {
		return echo.NewHTTPError(http.StatusForbidden, "insufficient privileges")
	}
	return nil
}
