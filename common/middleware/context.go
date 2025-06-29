package middleware

// ContextKey is a custom type for context keys (exported for cross-package use)
type ContextKey string

// MiddlewareContextKey returns the context key for user_id.
func MiddlewareContextKey() interface{} {
	return ContextKey("user_id")
}
