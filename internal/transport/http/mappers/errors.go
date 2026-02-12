package mappers

import "github.com/go-playground/validator/v10"

func MapValidationErrors(err error) map[string]string {
	out := make(map[string]string)
	if errs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range errs {
			out[e.Field()] = e.Tag()
		}
	}
	return out
}
