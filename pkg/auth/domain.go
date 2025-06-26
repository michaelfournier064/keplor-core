// Package auth exposes domain types used by the authentication service.
package auth

import "github.com/google/uuid"

// User represents a user data transfer object.
type User struct {
	ID            uuid.UUID
	Email         string
	Username      string
	Password      string
	CreatedAtUnix int64
	UpdatedAtUnix int64
	EmailVerified bool
}
