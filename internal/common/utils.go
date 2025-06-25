// Package platform provides utility helpers for validation and context keys.
package platform

import (
	"regexp"
	"time"
)

// NowUTC returns the current UTC time truncated to the nearest second.
func NowUTC() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

// containsWhitespace returns true if s has whitespace.
func ContainsWhitespace(s string) bool {
	for _, r := range s {
		if r == ' ' || r == '\n' || r == '\t' || r == '\r' {
			return true
		}
	}
	return false
}

// IsValidEmail returns true if the provided email is valid according to a simple regex.
func IsValidEmail(email string) bool {
	re := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	return re.MatchString(email)
}

// IsValidPassword returns true if the password meets the minimum length requirement and contains no whitespace.
func IsValidPassword(password string) bool {
	return len(password) >= 8 && len(password) <= 64 && !ContainsWhitespace(password)
}

// IsValidUsername returns true if the username is valid according to allowed characters and length.
func IsValidUsername(username string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9_!@#$%^&*\-+=.]{3,20}$`)
	return re.MatchString(username)
}

// ContextKey is a custom type for context keys (exported for cross-package use)
type ContextKey string

// Helper to get the context key for user_id
func MiddlewareContextKey() interface{} {
	return ContextKey("user_id")
}

// MiddlewareSessionKey returns the context key for session tokens.
func MiddlewareSessionKey() interface{} {
	return ContextKey("jti")
}

// Validation error messages used throughout the platform package.
const (
	// ErrMsgEmailRequired indicates a missing email address.
	ErrMsgEmailRequired = "email is required"
	// ErrMsgUsernameRequired indicates a missing username.
	ErrMsgUsernameRequired = "username is required"
	// ErrMsgPasswordRequired indicates a missing password.
	ErrMsgPasswordRequired = "password is required"
	// ErrMsgTokenRequired indicates a missing token.
	ErrMsgTokenRequired = "token is required"
	// ErrMsgNewPasswordRequired indicates a missing new password.
	ErrMsgNewPasswordRequired = "new password is required"
	// ErrMsgInvalidEmail reports an invalid email format.
	ErrMsgInvalidEmail = "invalid email format"
	// ErrMsgInvalidUsername reports an invalid username format.
	ErrMsgInvalidUsername = "username must be 3-20 characters and may include letters, numbers, and special characters .!@#$%^&*-+="
	// ErrMsgInvalidPassword reports an invalid password.
	ErrMsgInvalidPassword = "password must be at least 8 characters"
)
