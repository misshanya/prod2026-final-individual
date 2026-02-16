package guardrails

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	repo := newMockrepo(t)
	s := New(repo)
	assert.NotNil(t, s)
}
