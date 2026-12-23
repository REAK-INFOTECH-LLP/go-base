package services

import (
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
)

// Validator provides validation mainly validating structs within the web context
type Validator struct {
	// validator stores the underlying validator
	validator *validator.Validate
}

// NewValidator creats a new Validator
func NewValidator() *Validator {
	v := validator.New()

	// The maximum applies to bytes, rather than characters, because that is the limit of bcrypt.
	err := v.RegisterValidation("password", func(fl validator.FieldLevel) bool {
		pw := fl.Field().String()
		return utf8.RuneCountInString(pw) >= 8 && len(pw) <= 72
	})
	if err != nil {
		panic(err)
	}

	return &Validator{
		validator: v,
	}
}

// Validate validates a struct
func (v *Validator) Validate(i any) error {
	if err := v.validator.Struct(i); err != nil {
		return err
	}
	return nil
}
