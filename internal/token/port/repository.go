// Package port defines repository interfaces and token model for the token service.
package port

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Token represents a token record.
type Token struct {
	ID        string
	UserID    string
	Token     string
	Type      string
	ExpiresAt int64
	CreatedAt int64
}

// NewToken creates a Token with a generated ID.
func NewToken(userID, token, tokenType string, expiresAt time.Time) *Token {
	return &Token{
		ID:        uuid.NewString(),
		UserID:    userID,
		Token:     token,
		Type:      tokenType,
		ExpiresAt: expiresAt.UnixMilli(),
	}
}

// Repository defines methods for managing tokens in persistent storage.
type Repository interface {
	Delete(ctx context.Context, token string) error
	Find(ctx context.Context, token, tokenType string) (*Token, error)
	DeleteAll(ctx context.Context, userID string) error
	Save(ctx context.Context, t *Token) error
}
