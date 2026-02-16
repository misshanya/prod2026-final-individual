package errorz

import "errors"

var (
	ErrUserAlreadyExists     = errors.New("user already exists")
	ErrUserNotFound          = errors.New("user not found")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrUserIsNotApprover     = errors.New("user is not a approver")
	ErrUserIsNotExperimenter = errors.New("user is not a experimenter")
)
