package mappers

import (
	"prod3-2026/internal/models"
	v1 "prod3-2026/internal/transport/http/v1"

	openapitypes "github.com/oapi-codegen/runtime/types"
)

func ToV1User(u *models.User) *v1.User {
	email := openapitypes.Email(u.Email)
	id := u.ID
	role := v1.UserRole(u.Role)
	return &v1.User{
		Email: &email,
		Id:    &id,
		Role:  &role,
	}
}
