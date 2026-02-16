package dsl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       string
	}{
		{
			name:       "lowercase keywords",
			expression: "user.id == 1 AND user.country IN ['US', 'CA']",
			want:       "user.id == 1 and user.country in ['US', 'CA']",
		},
		{
			name:       "mixed case keywords",
			expression: "user.id == 1 AnD user.country In ['US', 'CA'] Or user.age > 18 NoT user.verified",
			want:       "user.id == 1 and user.country in ['US', 'CA'] or user.age > 18 not user.verified",
		},
		{
			name:       "no keywords",
			expression: "user.id == 1",
			want:       "user.id == 1",
		},
		{
			name:       "keywords inside words",
			expression: "user.android == 1 AND user.origin == 'source'",
			want:       "user.android == 1 and user.origin == 'source'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Normalize(tt.expression)
			assert.Equal(t, tt.want, got)
		})
	}
}
