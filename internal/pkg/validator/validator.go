package validator

import (
	"github.com/go-playground/validator/v10"
)

func ValidationErrors(err error) map[string]string {
	errors := make(map[string]string)

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, e := range ve {
			errors[e.Field()] = "field is required"
		}
	}
	return errors
}