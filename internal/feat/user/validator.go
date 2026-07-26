package user

import (
	"fmt"
	"reflect"
	"strings"

	"awe-api/pkg/httpx"

	"github.com/go-playground/validator/v10"
)

var validate = initValidator()

func initValidator() *validator.Validate {
	v := validator.New()
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	return v
}

func validateStruct(s any) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	verrs, ok := err.(validator.ValidationErrors)
	if !ok {
		return err
	}

	details := make(map[string]any)
	for _, e := range verrs {
		details[e.Field()] = messageForTag(e.Tag(), e.Param())
	}

	return httpx.AppError{
		Code:    ErrValidation.Code,
		Message: ErrValidation.Message,
		Status:  ErrValidation.Status,
		Details: details,
	}
}

func messageForTag(tag, param string) string {
	switch tag {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email"
	case "min":
		return fmt.Sprintf("must be at least %s characters", param)
	case "max":
		return fmt.Sprintf("must be at most %s characters", param)
	default:
		return fmt.Sprintf("failed validation: %s", tag)
	}
}

func (r *CreateUserRequestImpl) Validate() error {
	return validateStruct(r)
}

func (r *AuthenticateRequestImpl) Validate() error {
	return validateStruct(r)
}
