package experiments

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	repo := newMockrepo(t)
	userService := newMockuserService(t)
	flagsService := newMockflagsService(t)
	transactor := newMocktransactor(t)
	s := New(repo, userService, flagsService, transactor)
	assert.NotNil(t, s)
}
