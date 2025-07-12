// Package errors provides centralized error handling and error types for the Keplor Core API.
// It includes HTTP error types, validation errors, business logic errors, and helper functions
// for consistent error handling across the application.
//
// The package is organized into the following components:
//   - Error types: HTTPError, ValidationError for different error scenarios
//   - Error messages: Consistent error message constants across the application
//   - Helper functions: Utilities for error creation and conversion
//
// Example usage:
//
//	if user == nil {
//	    return errors.NewNotFoundError("User not found", nil)
//	}
//	if err := validateEmail(email); err != nil {
//	    return &errors.ValidationError{Field: "email", Message: errors.ErrMsgInvalidEmail}
//	}
//
// Dependencies:
//   - net/http: HTTP status codes for error responses
package errors

import (
	"net/http"
)

// Common error message constants for consistent naming across the application.
// These provide standardized error messages that can be used throughout the codebase.
const (
	ErrMsgEmailRequired        = "email is required"
	ErrMsgUsernameRequired     = "username is required"
	ErrMsgPasswordRequired     = "password is required"
	ErrMsgTokenRequired        = "token is required"
	ErrMsgNewPasswordRequired  = "new password is required"
	ErrMsgInvalidEmail         = "invalid email format"
	ErrMsgInvalidUsername      = "username must be 3-20 characters and may include letters, numbers, and special characters .!@#$%^&*-+="
	ErrMsgInvalidPassword      = "password must be at least 8 characters"
	ErrMsgInvalidTokenType     = "invalid token type"
	ErrMsgInvalidExpiresIn     = "expires_in must be greater than 0"
	ErrMsgIdentifierRequired   = "email or username is required"
	ErrMsgConfirmationRequired = "confirmation is required"
)

// ValidationError represents a validation error for a specific field.
// It provides structured error information for field-level validation failures.
//
// Fields:
//   - Field: The field name that failed validation
//   - Message: Human-readable error message describing the validation failure
//
// Example:
//
//	return &errors.ValidationError{
//	    Field:   "email",
//	    Message: "Invalid email format",
//	}
type ValidationError struct {
	Field   string
	Message string
}

// Error returns the string representation of the validation error.
// It formats the error as "field: message" for consistent error reporting.
//
// Returns:
//   - string: Formatted error message
func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// HTTPError provides an HTTP status code and message with an underlying error.
// It represents HTTP-specific errors with status codes and structured information.
//
// Fields:
//   - Status: HTTP status code for the error
//   - Message: Human-readable error message
//   - Err: Underlying error that caused this HTTP error
//
// Example:
//
//	return &errors.HTTPError{
//	    Status:  http.StatusNotFound,
//	    Message: "User not found",
//	    Err:     originalError,
//	}
type HTTPError struct {
	Status  int
	Message string
	Err     error
}

// Error returns the string representation of the HTTP error.
// It returns the underlying error message if available, otherwise the HTTP error message.
//
// Returns:
//   - string: Error message
func (e *HTTPError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

// NewHTTPError creates a new HTTPError with the specified status, message, and underlying error.
// This is the primary constructor for HTTP errors and must not be redeclared elsewhere.
// All files should import and use this shared helper for consistency.
//
// Parameters:
//   - status: HTTP status code for the error
//   - message: Human-readable error message
//   - err: Underlying error that caused this HTTP error (can be nil)
//
// Returns:
//   - *HTTPError: New HTTP error instance
//
// Example:
//
//	return errors.NewHTTPError(http.StatusBadRequest, "Invalid input", validationError)
func NewHTTPError(status int, message string, err error) *HTTPError {
	return &HTTPError{
		Status:  status,
		Message: message,
		Err:     err,
	}
}

// ToHTTPResponse converts an error to HTTP status code and message.
// It handles different error types and returns appropriate HTTP responses.
//
// Parameters:
//   - err: Error to convert
//
// Returns:
//   - int: HTTP status code
//   - string: Error message suitable for HTTP response
//
// Example:
//
//	status, message := errors.ToHTTPResponse(err)
//	http.Error(w, message, status)
func ToHTTPResponse(err error) (int, string) {
	switch e := err.(type) {
	case *HTTPError:
		return e.Status, e.Message
	case *ValidationError:
		return http.StatusBadRequest, e.Message
	default:
		return http.StatusInternalServerError, "Internal server error"
	}
}
