package internalerrors

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func ValidateStruct(obj interface{}) error {
	validate := validator.New()
	err := validate.Struct(obj)
	if err == nil {
		return nil
	}

	validationErrors := err.(validator.ValidationErrors)
	validationError := validationErrors[0]

	field := validationError.Field()
	tag := validationError.Tag()

	switch tag {
	case "required":
		return fmt.Errorf("%s is required", field)
	case "min":
		return fmt.Errorf("%s must be at least %s characters", field, validationError.Param())
	case "max":
		return fmt.Errorf("%s must be at most %s characters", field, validationError.Param())
	case "email":
		return fmt.Errorf("%s must be a valid email", field)
	case "oneof":
		return fmt.Errorf("%s must be one of [%s]", field, validationError.Param())
	default:
		return fmt.Errorf("%s is %s", field, tag)
	}
}
