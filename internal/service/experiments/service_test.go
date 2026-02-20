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
	learningsService := newMocklearningsService(t)
	transactor := newMocktransactor(t)
	s := New(repo, userService, flagsService, notificationService, learningsService, transactor)
	assert.NotNil(t, s)
}
