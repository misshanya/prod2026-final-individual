package experiments

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	repo := newMockrepo(t)
	userService := newMockuserService(t)
	flagsService := newMockflagsService(t)
	notificationService := newMocknotificationService(t)
	transactor := newMocktransactor(t)
	s := New(repo, userService, flagsService, notificationService, transactor)
	assert.NotNil(t, s)
}
