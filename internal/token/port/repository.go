package port

import (
	"context"
	"time"
)

// Token represents the DB model for a token.
type Token struct {
	ID        string `gorm:"primaryKey;type:varchar(64)"`
	UserID    string `gorm:"index;not null;type:varchar(64)"`
	Token     string `gorm:"uniqueIndex;not null;type:varchar(255)"`
	Type      string `gorm:"index;not null;type:varchar(32)"`
	ExpiresAt int64  `gorm:"not null"`
	CreatedAt int64  `gorm:"autoCreateTime:milli"`
}

// ExpiresAtTime converts the stored milliseconds to time.Time.
func (t *Token) ExpiresAtTime() time.Time {
	return time.UnixMilli(t.ExpiresAt)
}

// Repository defines methods for managing tokens in persistent storage.
type Repository interface {
	Delete(ctx context.Context, token string) error
	Find(ctx context.Context, token, tokenType string) (*Token, error)
	DeleteAll(ctx context.Context, userID string) error
	Save(ctx context.Context, t *Token) error
}
