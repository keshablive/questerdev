package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError represents a domain-specific error with code and message
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the wrapped error
func (e *AppError) Unwrap() error {
	return e.Err
}

// Wrap wraps an error with context
func (e *AppError) Wrap(err error) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: e.Message,
		Err:     err,
	}
}

// WithMessage returns a copy with a custom message
func (e *AppError) WithMessage(msg string) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: msg,
		Err:     e.Err,
	}
}

// Pre-defined domain errors
var (
	// ErrNotFound indicates resource was not found
	ErrNotFound = &AppError{Code: "NOT_FOUND", Message: "Resource not found"}

	// ErrUnauthorized indicates missing or invalid authentication
	ErrUnauthorized = &AppError{Code: "UNAUTHORIZED", Message: "Authentication required"}

	// ErrForbidden indicates insufficient permissions
	ErrForbidden = &AppError{Code: "FORBIDDEN", Message: "Access denied"}

	// ErrValidation indicates input validation failed
	ErrValidation = &AppError{Code: "VALIDATION_ERROR", Message: "Validation failed"}

	// ErrConflict indicates resource conflict (e.g., duplicate)
	ErrConflict = &AppError{Code: "CONFLICT", Message: "Resource already exists"}

	// ErrBadRequest indicates malformed request
	ErrBadRequest = &AppError{Code: "BAD_REQUEST", Message: "Invalid request"}

	// ErrInternal indicates internal server error
	ErrInternal = &AppError{Code: "INTERNAL_ERROR", Message: "Internal server error"}

	// ErrTenantRequired indicates missing tenant ID
	ErrTenantRequired = &AppError{Code: "TENANT_REQUIRED", Message: "Tenant ID is required"}

	// ErrTokenExpired indicates JWT token has expired
	ErrTokenExpired = &AppError{Code: "TOKEN_EXPIRED", Message: "Token has expired"}

	// ErrTokenInvalid indicates JWT token is invalid
	ErrTokenInvalid = &AppError{Code: "TOKEN_INVALID", Message: "Invalid token"}
)

// ToHTTPStatus maps an error to an HTTP status code
func ToHTTPStatus(err error) int {
	var appErr *AppError
	if errors.As(err, &appErr) {
		switch appErr.Code {
		case "NOT_FOUND":
			return http.StatusNotFound
		case "UNAUTHORIZED", "TOKEN_EXPIRED", "TOKEN_INVALID":
			return http.StatusUnauthorized
		case "FORBIDDEN":
			return http.StatusForbidden
		case "VALIDATION_ERROR", "BAD_REQUEST", "TENANT_REQUIRED":
			return http.StatusBadRequest
		case "CONFLICT":
			return http.StatusConflict
		default:
			return http.StatusInternalServerError
		}
	}
	return http.StatusInternalServerError
}

// IsNotFound checks if error is a not found error
func IsNotFound(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr) && appErr.Code == "NOT_FOUND"
}

// IsUnauthorized checks if error is an unauthorized error
func IsUnauthorized(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr) && (appErr.Code == "UNAUTHORIZED" || appErr.Code == "TOKEN_EXPIRED" || appErr.Code == "TOKEN_INVALID")
}

// IsValidation checks if error is a validation error
func IsValidation(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr) && appErr.Code == "VALIDATION_ERROR"
}
