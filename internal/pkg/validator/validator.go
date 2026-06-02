package validatorx

import (
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func Validate(v any) map[string]string {
	err := validate.Struct(v)
	if err == nil {
		return nil
	}

	errors := map[string]string{}
	for _, e := range err.(validator.ValidationErrors) {
		errors[e.Field()] = e.Tag()
	}
	return errors
}
