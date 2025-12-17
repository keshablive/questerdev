package validation

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

// Init initializes the validator with custom validations
func Init() {
	validate = validator.New()

	// Use JSON tag names for error messages
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
}

// Struct validates a struct and returns an error if invalid
func Struct(s interface{}) error {
	if validate == nil {
		Init()
	}
	return validate.Struct(s)
}

// Var validates a single variable
func Var(field interface{}, tag string) error {
	if validate == nil {
		Init()
	}
	return validate.Var(field, tag)
}

// ValidationError represents a field validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []ValidationError

// Error implements the error interface
func (ve ValidationErrors) Error() string {
	var parts []string
	for _, e := range ve {
		parts = append(parts, fmt.Sprintf("%s: %s", e.Field, e.Message))
	}
	return strings.Join(parts, "; ")
}

// FormatErrors converts validator errors to structured format
func FormatErrors(err error) ValidationErrors {
	var errors ValidationErrors

	validatorErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return errors
	}

	for _, e := range validatorErrors {
		errors = append(errors, ValidationError{
			Field:   e.Field(),
			Message: formatErrorMessage(e),
		})
	}

	return errors
}

// FormatErrorsMap converts validator errors to a map
func FormatErrorsMap(err error) map[string]string {
	result := make(map[string]string)

	validatorErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return result
	}

	for _, e := range validatorErrors {
		result[e.Field()] = formatErrorMessage(e)
	}

	return result
}

// formatErrorMessage creates a human-readable error message
func formatErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Must be a valid email address"
	case "min":
		return fmt.Sprintf("Must be at least %s characters", e.Param())
	case "max":
		return fmt.Sprintf("Must be at most %s characters", e.Param())
	case "len":
		return fmt.Sprintf("Must be exactly %s characters", e.Param())
	case "uuid":
		return "Must be a valid UUID"
	case "url":
		return "Must be a valid URL"
	case "oneof":
		return fmt.Sprintf("Must be one of: %s", e.Param())
	case "gte":
		return fmt.Sprintf("Must be greater than or equal to %s", e.Param())
	case "lte":
		return fmt.Sprintf("Must be less than or equal to %s", e.Param())
	case "alphanum":
		return "Must contain only alphanumeric characters"
	default:
		return fmt.Sprintf("Failed validation: %s", e.Tag())
	}
}
