package dto

import (
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func init() {
	validate, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		panic("failed to register DTO validation")
	}

	if err := validate.RegisterValidation("notblank", func(field validator.FieldLevel) bool {
		return strings.TrimSpace(field.Field().String()) != ""
	}); err != nil {
		panic("failed to register notblank validation: " + err.Error())
	}

	if err := validate.RegisterValidation("maxbytes", func(field validator.FieldLevel) bool {
		return len(field.Field().String()) <= 72
	}); err != nil {
		panic("failed to register maxbytes validation: " + err.Error())
	}
}
