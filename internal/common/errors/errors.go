package errors

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	// ErrNotFound indicates a requested resource was not found.
	ErrNotFound = NewHTTPError(http.StatusNotFound, "resource not found", nil)
	// ErrConflict signals that a resource already exists.
	ErrConflict = NewHTTPError(http.StatusConflict, "resource conflict", nil)
	// ErrUnauthorized represents missing or invalid credentials.
	ErrUnauthorized = NewHTTPError(http.StatusUnauthorized, "unauthorized", nil)
	// ErrBadRequest denotes malformed input.
	ErrBadRequest = NewHTTPError(http.StatusBadRequest, "bad request", nil)
	// ErrInvalidOrExpiredToken indicates token validation failed.
	ErrInvalidOrExpiredToken = NewHTTPError(http.StatusUnauthorized, "invalid or expired token", nil)
)

// APIError is a structured API error for consistent error responses.
type APIError struct {
	Code    int    `json:"code"`             // HTTP status code or custom error code
	Message string `json:"message"`          // Error message
	Detail  string `json:"detail,omitempty"` // Optional detailed error information
}

// Error implements the error interface for APIError.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil> APIError"
	}
	return fmt.Sprintf("APIError %d: %s (%s)", e.Code, e.Message, e.Detail)
}

// NewAPIError creates a new APIError with the given code, message, and detail.
func NewAPIError(code int, message, detail string) *APIError {
	return &APIError{Code: code, Message: message, Detail: detail}
}

// WrapError wraps an error with additional context information.
func WrapError(context string, err error) error {
	return NewHTTPError(http.StatusInternalServerError, context, err)
}

// New returns a new error with the given message.
func New(msg string) error {
	return NewHTTPError(http.StatusBadRequest, msg, nil)
}

// ValidationError represents a validation error for a specific field.
type ValidationError struct {
	Field   string // The field that failed validation
	Message string // The validation error message
}

// Error implements the error interface for ValidationError.
func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// BusinessError represents a business logic error.
type BusinessError struct {
	Reason string // The reason for the business error
}

// Error implements the error interface for BusinessError.
func (e *BusinessError) Error() string {
	return e.Reason
}

// SanitizeError returns a user-safe error message for the given error.
func SanitizeError(err error) string {
	switch e := err.(type) {
	case *ValidationError:
		return e.Message
	case *BusinessError:
		return e.Reason
	default:
		return "An unexpected error occurred."
	}
}

// HTTPError provides an HTTP status code and message with an underlying error.
type HTTPError struct {
	Status  int
	Message string
	Err     error
}

func (e *HTTPError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

// NewHTTPError creates a new HTTPError.
// Must not be redeclared elsewhere. All files should import and use this shared helper.
func NewHTTPError(status int, message string, err error) *HTTPError {
	return &HTTPError{
		Status:  status,
		Message: message,
		Err:     err,
	}
}

// ToHTTPResponse extracts status/message from any error, defaulting to 500.
// Remove duplicate or local declarations in other files and always use this shared helper.
func ToHTTPResponse(err error) (int, string) {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		return httpErr.Status, httpErr.Message
	}
	return http.StatusInternalServerError, "Internal error"
}
