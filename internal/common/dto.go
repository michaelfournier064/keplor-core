package common

import "fmt"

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
