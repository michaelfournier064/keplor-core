// Package api provides centralized request and response handling utilities for the Keplor Core API.
// It includes request parsing, validation, error handling, and response formatting.
//
// The package is organized into the following components:
//   - Request parsing: JSON body parsing, query parameter parsing, and validation
//   - Response handling: Structured error and success response formatting
//   - Middleware: Request validation and content-type checking middleware
//   - Utilities: Helper functions for common request/response operations
//
// Example usage:
//
//	var req RegisterRequest
//	if err := api.HandleRequestParse(w, r, &req); err != nil {
//	    return // Error response is automatically written
//	}
//	api.WriteSuccess(w, http.StatusOK, response, "Operation successful")
//
// Dependencies:
//   - common/errors: Error types and validation error handling
//   - net/http: HTTP request and response handling
//   - encoding/json: JSON parsing and encoding
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// APIResponse is a generic API response structure with improved error handling and metadata.
// It provides a consistent format for all API responses with type safety through generics.
//
// Fields:
//   - Success: Boolean indicating if the operation was successful
//   - Message: Human-readable message about the operation
//   - Data: Endpoint-specific response data (only present on success)
//   - Errors: Array of structured error details (only present on failure)
//   - Meta: Metadata about the response including timestamp and version
//
// Example:
//
//	response := api.APIResponse[UserData]{
//	    Success: true,
//	    Message: "User created successfully",
//	    Data:    userData,
//	    Meta:    &api.MetaInfo{Timestamp: time.Now(), Version: "1.0.0"},
//	}
type APIResponse[T any] struct {
	Success bool       `json:"success"`           // Boolean indicating if the operation was successful
	Message string     `json:"message,omitempty"` // Human-readable message about the operation
	Data    T          `json:"data,omitempty"`    // Endpoint-specific response data (only present on success)
	Errors  []APIError `json:"errors,omitempty"`  // Array of structured error details (only present on failure)
	Meta    *MetaInfo  `json:"meta,omitempty"`    // Metadata about the response including timestamp and version
}

// APIError represents a structured error with field information.
// It provides detailed error information for API consumers.
//
// Fields:
//   - Field: The field that caused the error (optional)
//   - Message: Human-readable error message
//   - Code: Machine-readable error code for programmatic handling
//
// Example:
//
//	error := api.APIError{
//	    Field:   "email",
//	    Message: "Invalid email format",
//	    Code:    "VALIDATION_ERROR",
//	}
type APIError struct {
	Field   string `json:"field,omitempty"` // The field that caused the error (optional)
	Message string `json:"message"`         // Human-readable error message
	Code    string `json:"code,omitempty"`  // Machine-readable error code for programmatic handling
}

// MetaInfo contains metadata about the API response.
// It provides context about when the response was generated and the API version.
//
// Fields:
//   - Timestamp: When the response was generated
//   - Version: API version identifier
//   - RequestID: Unique request identifier for tracing (optional)
//
// Example:
//
//	meta := &api.MetaInfo{
//	    Timestamp: time.Now(),
//	    Version:   "1.0.0",
//	    RequestID: "req_123456789",
//	}
type MetaInfo struct {
	Timestamp time.Time `json:"timestamp"`            // When the response was generated
	Version   string    `json:"version"`              // API version identifier
	RequestID string    `json:"request_id,omitempty"` // Unique request identifier for tracing (optional)
}

// WriteJSON writes a JSON response with the given status code and data.
// It handles JSON encoding and sets appropriate headers for API responses.
//
// Parameters:
//   - w: HTTP response writer
//   - statusCode: HTTP status code to return
//   - response: API response structure to encode
//
// Example:
//
//	response := api.APIResponse[UserData]{Success: true, Data: userData}
//	api.WriteJSON(w, http.StatusOK, response)
func WriteJSON[T any](w http.ResponseWriter, statusCode int, response APIResponse[T]) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		// If JSON encoding fails, write a simple error response
		w.WriteHeader(http.StatusInternalServerError)
		if _, writeErr := w.Write([]byte(`{"success":false,"message":"Internal server error"}`)); writeErr != nil {
			log.Printf("Failed to write error response: %v", writeErr)
		}
	}
}

// WriteSuccess writes a successful API response with the given data and message.
// It automatically creates a properly formatted success response with metadata.
//
// Parameters:
//   - w: HTTP response writer
//   - statusCode: HTTP status code to return
//   - data: Response data to include
//   - message: Success message to include
//
// Example:
//
//	api.WriteSuccess(w, http.StatusOK, userData, "User created successfully")
func WriteSuccess[T any](w http.ResponseWriter, statusCode int, data T, message string) {
	response := APIResponse[T]{
		Success: true,
		Message: message,
		Data:    data,
		Meta: &MetaInfo{
			Timestamp: time.Now(),
			Version:   "1.0.0",
		},
	}
	WriteJSON(w, statusCode, response)
}

// WriteError writes an error API response with the given message and error details.
// It automatically creates a properly formatted error response with metadata.
//
// Parameters:
//   - w: HTTP response writer
//   - statusCode: HTTP status code to return
//   - message: Error message to include
//   - errors: Array of structured error details
//
// Example:
//
//	api.WriteError[interface{}](w, http.StatusBadRequest, "Validation failed", []api.APIError{
//	    {Field: "email", Message: "Invalid email", Code: "VALIDATION_ERROR"},
//	})
func WriteError[T any](w http.ResponseWriter, statusCode int, message string, errors []APIError) {
	response := APIResponse[T]{
		Success: false,
		Message: message,
		Errors:  errors,
		Meta: &MetaInfo{
			Timestamp: time.Now(),
			Version:   "1.0.0",
		},
	}
	WriteJSON(w, statusCode, response)
}

// WriteValidationError writes a validation error response with field information.
// It provides a convenient way to write validation errors with consistent formatting.
//
// Parameters:
//   - w: HTTP response writer
//   - field: The field that failed validation
//   - message: Validation error message
//   - code: Error code for programmatic handling
//
// Example:
//
//	api.WriteValidationError(w, "email", "Invalid email format", "INVALID_EMAIL")
func WriteValidationError(w http.ResponseWriter, field, message, code string) {
	WriteError[interface{}](w, http.StatusBadRequest, "Validation failed", []APIError{
		{Field: field, Message: message, Code: code},
	})
}

// WriteAuthenticationError writes an authentication error response.
// It provides a convenient way to write authentication errors with consistent formatting.
//
// Parameters:
//   - w: HTTP response writer
//   - message: Authentication error message
//   - code: Error code for programmatic handling
//
// Example:
//
//	api.WriteAuthenticationError(w, "Invalid credentials", "AUTHENTICATION_FAILED")
func WriteAuthenticationError(w http.ResponseWriter, message, code string) {
	WriteError[interface{}](w, http.StatusUnauthorized, message, []APIError{
		{Message: message, Code: code},
	})
}

// WriteAuthorizationError writes an authorization error response.
// It provides a convenient way to write authorization errors with consistent formatting.
//
// Parameters:
//   - w: HTTP response writer
//   - message: Authorization error message
//   - code: Error code for programmatic handling
//
// Example:
//
//	api.WriteAuthorizationError(w, "Unauthorized access", "UNAUTHORIZED")
func WriteAuthorizationError(w http.ResponseWriter, message, code string) {
	WriteError[interface{}](w, http.StatusForbidden, message, []APIError{
		{Message: message, Code: code},
	})
}

// WriteInternalServerError writes an internal server error response.
// It provides a convenient way to write server errors with consistent formatting.
//
// Parameters:
//   - w: HTTP response writer
//   - message: Server error message
//   - code: Error code for programmatic handling
//
// Example:
//
//	api.WriteInternalServerError(w, "Database connection failed", "DATABASE_ERROR")
func WriteInternalServerError(w http.ResponseWriter, message, code string) {
	WriteError[interface{}](w, http.StatusInternalServerError, message, []APIError{
		{Message: message, Code: code},
	})
}
