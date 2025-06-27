package common

import (
	"context"
	"time"

	tokenport "github.com/KeplorStudios/keplor-core/internal/token/port"
)

// TokenService defines operations for managing tokens.
type TokenService interface {
	GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error)
	ValidateToken(ctx context.Context, plainToken, tokenType string) (*tokenport.Token, error)
	DeleteToken(ctx context.Context, plainToken string) error
	DeleteAllTokens(ctx context.Context, userID string) error
}
