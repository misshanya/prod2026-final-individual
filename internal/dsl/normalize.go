package dsl

import (
	"regexp"
	"strings"
)

var (
	reKeywords = regexp.MustCompile(`(?i)\b(AND|OR|NOT|IN)\b`)
)

func Normalize(expression string) string {
	return reKeywords.ReplaceAllStringFunc(expression, func(s string) string {
		return strings.ToLower(s)
	})
}
