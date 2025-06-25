// Package token defines a public TokenService interface for creating and validating tokens.
package token

import (
	"context"
	"time"
)

// TokenService defines token operations.
type TokenService interface {
	GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error)
	ValidateToken(ctx context.Context, plainToken, tokenType string) (*Token, error)
	DeleteToken(ctx context.Context, plainToken string) error
	DeleteAllTokens(ctx context.Context, userID string) error
}
