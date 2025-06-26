// Package platform contains DTO helpers shared by multiple packages.
package platform

import (
	"errors"
	"fmt"
)

// Response is a generic API response structure for HTTP handlers.
type Response struct {
	Success bool        `json:"success"`           // Indicates if the request was successful
	Message string      `json:"message,omitempty"` // Optional message for the response
	Data    interface{} `json:"data,omitempty"`    // Optional data payload
	Error   *APIError   `json:"error,omitempty"`   // Optional error details
}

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

// NewAPIError creates a new APIError instance.
func NewAPIError(code int, message, detail string) *APIError {
	return &APIError{Code: code, Message: message, Detail: detail}
}

// WrapError wraps an existing error with additional context.
func WrapError(context string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", context, err)
}

// New creates a new error with the given message.
func New(msg string) error {
	return errors.New(msg)
}
