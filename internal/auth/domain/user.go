// Package domain defines core auth types independent of storage concerns.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// User represents a system user account used throughout the core domain.
type User struct {
	ID            uuid.UUID 
	Email         string    
	Username      string    
	Password      string    
	CreatedAt     time.Time 
	UpdatedAt     time.Time 
	EmailVerified bool      
}
