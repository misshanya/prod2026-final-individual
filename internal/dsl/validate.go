package dsl

import (
	"prod3-2026/internal/errorz"

	"github.com/expr-lang/expr"
)

func Validate(expression string) error {
	_, err := expr.Compile(Normalize(expression))
	if err != nil {
		return errorz.ErrInvalidTargeting
	}
	return nil
}
