// Package middleware provides HTTP middleware components for the Keplor Core API.
// It includes context management, authentication middleware, and request processing utilities.
//
// The package is organized into the following components:
//   - Context management: Request context key definitions and utilities
//   - Authentication middleware: JWT token validation and user context injection
//   - Request processing: Common middleware for logging, validation, and error handling
//
// Example usage:
//
//	userID := r.Context().Value(middleware.MiddlewareContextKey()).(string)
//	// Use userID for authenticated operations
//
// Dependencies:
//   - net/http: HTTP request and response handling
package middleware

// ContextKey is a custom type for context keys (exported for cross-package use).
// It provides type safety for context key operations and prevents key collisions.
type ContextKey string

// MiddlewareContextKey returns the context key for user_id.
// This function provides a centralized way to access the user ID from request context
// after authentication middleware has processed the request.
//
// Returns:
//   - interface{}: The context key for user_id that can be used with context.Value()
//
// Example:
//
//	userID, ok := r.Context().Value(middleware.MiddlewareContextKey()).(string)
//	if !ok {
//	    // Handle missing user ID
//	}
func MiddlewareContextKey() interface{} {
	return ContextKey("user_id")
}
