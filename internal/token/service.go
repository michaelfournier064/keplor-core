// Package token provides token management functionality for the Keplor Core API.
// It includes token generation, validation, deletion, and management operations.
//
// The package is organized into the following components:
//   - Service: Business logic implementation for token operations
//   - Repository: Data access layer for token persistence
//   - DTOs: Request and response data structures for token operations
//   - Handlers: HTTP request handlers for token endpoints
//
// Example usage:
//
//	tokenService := token.NewService(tokenRepo)
//	token, err := tokenService.GenerateToken(ctx, userID, "access", time.Hour)
//	if err != nil {
//	    // Handle token generation error
//	}
//
// Dependencies:
//   - common/errors: Error types and HTTP error handling
//   - common/utils: Utility functions for time operations
//   - crypto/rand: Cryptographically secure random number generation
//   - crypto/sha256: SHA-256 hashing for token security
package token

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"time"

	"github.com/KeplorStudios/keplor-core/common/errors"
)

// Token represents the payload for token operations.
// Contains the token hash, user association, type, and expiration information.
type Token struct {
	ID        string    `json:"id"`         // Token hash (SHA-256)
	UserID    string    `json:"user_id"`    // Associated user ID
	Type      string    `json:"type"`       // Token type (access, refresh, etc.)
	ExpiresAt time.Time `json:"expires_at"` // Expiration timestamp
}

// TokenService defines token management operations.
// Provides methods for generating, validating, and managing tokens.
type TokenService interface {
	GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error)
	ValidateToken(ctx context.Context, plainToken, tokenType string) (*Token, error)
	DeleteToken(ctx context.Context, plainToken string) error
	DeleteAllTokens(ctx context.Context, userID string) error
	DeleteAllOfType(ctx context.Context, userID, tokenType string) error
}

// Service implements TokenService using a repository.
type Service struct {
	repo TokenRepository // Token repository for data access
}

// NewService creates a new token service with the given repository.
//
// Parameters:
//   - repo: Token repository for data access operations
//
// Returns:
//   - *Service: Initialized token service
func NewService(repo TokenRepository) *Service {
	return &Service{repo: repo}
}

// generateToken creates a cryptographically secure random token.
//
// Parameters:
//   - r: Random number generator for token creation
//
// Returns:
//   - string: Plain text token
//   - string: Hashed token for storage
//   - error: Error if token generation fails
func generateToken(r io.Reader) (string, string, error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", "", err
	}
	token := hex.EncodeToString(b)
	hashedToken := hashToken(token)
	return token, hashedToken, nil
}

// hashToken creates a SHA-256 hash of the provided token.
//
// Parameters:
//   - token: Plain text token to hash
//
// Returns:
//   - string: SHA-256 hash of the token
func hashToken(token string) string {
	h := sha256.New()
	h.Write([]byte(token))
	return hex.EncodeToString(h.Sum(nil))
}

// GenerateToken creates a new token for the specified user and type.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - userID: User identifier for token association
//   - tokenType: Type of token to generate
//   - expiresIn: Duration until token expiration
//
// Returns:
//   - string: Generated plain text token
//   - error: HTTPError if token generation fails
func (s *Service) GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error) {
	// Delete all previous tokens of this type for the user
	_ = s.repo.DeleteAllOfType(ctx, userID, tokenType)
	plainToken, hashedToken, err := generateToken(rand.Reader)
	if err != nil {
		return "", errors.NewHTTPError(500, "failed to generate token", err)
	}
	token := &Token{
		ID:        hashedToken,
		UserID:    userID,
		Type:      tokenType,
		ExpiresAt: time.Now().Add(expiresIn),
	}
	if err := s.repo.Save(ctx, token); err != nil {
		return "", errors.NewHTTPError(500, "failed to save token", err)
	}
	return plainToken, nil
}

// ValidateToken validates a token and returns its details if valid.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - plainToken: Plain text token to validate
//   - tokenType: Expected token type
//
// Returns:
//   - *Token: Token metadata if valid
//   - error: HTTPError if token is invalid or expired
func (s *Service) ValidateToken(ctx context.Context, plainToken, tokenType string) (*Token, error) {
	hashedToken := hashToken(plainToken)
	token, err := s.repo.Find(ctx, hashedToken, tokenType)
	if err != nil {
		return nil, errors.NewHTTPError(401, "invalid or expired token", err)
	}
	if token.ExpiresAt.Before(time.Now()) {
		// Delete expired token
		_ = s.repo.Delete(ctx, hashedToken)
		return nil, errors.NewHTTPError(401, "token expired", nil)
	}
	return token, nil
}

// DeleteToken removes a specific token from the database.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - plainToken: Plain text token to delete
//
// Returns:
//   - error: HTTPError if token deletion fails
func (s *Service) DeleteToken(ctx context.Context, plainToken string) error {
	hashedToken := hashToken(plainToken)
	return s.repo.Delete(ctx, hashedToken)
}

// DeleteAllTokens removes all tokens for a specific user.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - userID: User identifier whose tokens should be deleted
//
// Returns:
//   - error: HTTPError if token deletion fails
func (s *Service) DeleteAllTokens(ctx context.Context, userID string) error {
	return s.repo.DeleteAll(ctx, userID)
}

func (s *Service) DeleteAllOfType(ctx context.Context, userID, tokenType string) error {
	return s.repo.DeleteAllOfType(ctx, userID, tokenType)
}
