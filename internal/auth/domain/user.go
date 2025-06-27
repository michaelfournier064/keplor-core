// The struct doubles as the GORM model to avoid unnecessary conversions.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// User represents a system user account. GORM tags are included since this
// struct is used directly as the persistence model.
type User struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email         string    `gorm:"uniqueIndex;not null"`
	Username      string    `gorm:"uniqueIndex;not null"`
	Password      string    `gorm:"not null"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`
	EmailVerified bool      `gorm:"not null"`
}
