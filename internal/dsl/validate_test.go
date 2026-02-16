package dsl

import (
	"testing"

	"prod3-2026/internal/errorz"

	"github.com/stretchr/testify/assert"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		wantErr    bool
		errIs      error
	}{
		{
			name:       "valid expression",
			expression: "user.id == 1",
			wantErr:    false,
		},
		{
			name:       "valid complex expression",
			expression: "user.id == 1 AND user.country IN ['US', 'CA'] OR user.age > 18",
			wantErr:    false,
		},
		{
			name:       "invalid expression syntax",
			expression: "user.id ==",
			wantErr:    true,
			errIs:      errorz.ErrInvalidTargeting,
		},
		{
			name:       "invalid expression unknown operator",
			expression: "user.id !!! 1",
			wantErr:    true,
			errIs:      errorz.ErrInvalidTargeting,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.expression)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errIs != nil {
					assert.ErrorIs(t, err, tt.errIs)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
