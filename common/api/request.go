// Package api provides centralized request and response handling utilities for the Keplor Core API.
// It includes request parsing, validation, error handling, and response formatting with consistent
// patterns across all API endpoints.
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
	"fmt"
	"net/http"
	"strings"
)

// RequestContext struct provides context information extracted from HTTP requests.
// It contains request metadata that can be used for logging, tracing, and request handling.
//
// Fields:
//   - RequestID: Unique request identifier from X-Request-ID header
//   - UserID: User identifier from X-User-ID header
//   - IP: Client IP address (handles proxy forwarding)
//   - UserAgent: User agent string from request
type RequestContext struct {
	RequestID string // Unique request identifier from X-Request-ID header
	UserID    string // User identifier from X-User-ID header
	IP        string // Client IP address (handles proxy forwarding)
	UserAgent string // User agent string from request
}

// GetRequestContext extracts context information from an HTTP request.
// It parses headers and request information to create a RequestContext struct.
//
// Parameters:
//   - r: HTTP request to extract context from
//
// Returns:
//   - *RequestContext: Extracted request context information
//
// Example:
//
//	ctx := api.GetRequestContext(r)
//	log.Info("Request received", "request_id", ctx.RequestID, "ip", ctx.IP)
func GetRequestContext(r *http.Request) *RequestContext {
	return &RequestContext{
		RequestID: r.Header.Get("X-Request-ID"),
		UserID:    r.Header.Get("X-User-ID"),
		IP:        getClientIP(r),
		UserAgent: r.UserAgent(),
	}
}

// getClientIP extracts the client IP address from the request.
// It handles proxy forwarding by checking X-Forwarded-For and X-Real-IP headers.
//
// Parameters:
//   - r: HTTP request to extract IP from
//
// Returns:
//   - string: Client IP address
func getClientIP(r *http.Request) string {
	// Check for forwarded IP from proxy
	if forwardedFor := r.Header.Get("X-Forwarded-For"); forwardedFor != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		if commaIndex := strings.Index(forwardedFor, ","); commaIndex != -1 {
			return strings.TrimSpace(forwardedFor[:commaIndex])
		}
		return strings.TrimSpace(forwardedFor)
	}

	// Check for real IP from proxy
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}

	// Fall back to remote address
	return r.RemoteAddr
}

// RequestMiddleware provides middleware functions for request handling.
// It includes content-type validation middleware.
type RequestMiddleware struct{}

// NewRequestMiddleware creates a new request middleware instance.
// The middleware provides functions for validating and processing HTTP requests.
//
// Returns:
//   - *RequestMiddleware: Initialized request middleware
//
// Example:
//
//	middleware := api.NewRequestMiddleware()
//	router.Use(middleware.ValidateContentType)
func NewRequestMiddleware() *RequestMiddleware {
	return &RequestMiddleware{}
}

// ValidateContentType middleware validates that requests have the correct content-type.
// It ensures that requests with a body have application/json content-type.
//
// Parameters:
//   - next: Next HTTP handler in the middleware chain
//
// Returns:
//   - http.Handler: Middleware handler function
//
// Example:
//
//	router.Use(middleware.ValidateContentType)
func (m *RequestMiddleware) ValidateContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only validate content-type for requests that might have a body
		if r.Method == "POST" || r.Method == "PUT" || r.Method == "PATCH" {
			contentType := r.Header.Get("Content-Type")
			if !strings.Contains(contentType, "application/json") {
				WriteValidationError(w, "content_type", "Content-Type must be application/json", "INVALID_CONTENT_TYPE")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// HandleRequestParseWithLogging parses a request body and logs any errors.
// It provides a convenient way to parse requests with automatic error logging.
//
// Parameters:
//   - w: HTTP response writer
//   - r: HTTP request to parse
//   - req: Request struct to parse into
//   - logger: Logger interface for error logging
//
// Returns:
//   - error: Parsing error if the operation fails
//
// Example:
//
//	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
//	    return // Error response is automatically written
//	}
func HandleRequestParseWithLogging[T any](w http.ResponseWriter, r *http.Request, req *T, logger interface {
	LogError(msg string, err error, fields ...interface{})
}) error {
	if r.Body == nil {
		WriteValidationError(w, "body", "Request body is required", "MISSING_BODY")
		return fmt.Errorf("request body is required")
	}

	contentType := r.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		WriteValidationError(w, "content_type", "Content-Type must be application/json", "INVALID_CONTENT_TYPE")
		return fmt.Errorf("invalid content type: %s", contentType)
	}

	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		logger.LogError("Failed to parse request body", err, "content_type", contentType)
		WriteValidationError(w, "body", "Invalid JSON format", "INVALID_JSON")
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	return nil
}
