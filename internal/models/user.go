package models

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	UserRoleAdmin        UserRole = "ADMIN"
	UserRoleExperimenter UserRole = "EXPERIMENTER"
	UserRoleApprover     UserRole = "APPROVER"
	UserRoleViewer       UserRole = "VIEWER"
)

type User struct {
	ID        uuid.UUID
	Email     string
	Password  string
	Role      UserRole
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ApprovalConfig struct {
	UserID       uuid.UUID
	MinApprovals int
	Approvers    []uuid.UUID
}

type UserWithSettings struct {
	*User
	Settings *ApprovalConfig
}
