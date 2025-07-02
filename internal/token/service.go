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
	"github.com/KeplorStudios/keplor-core/common/utils"
)

// Token represents a token with metadata for validation and management.
// It contains the token hash, user association, type, and expiration information.
type Token struct {
	ID        string    `gorm:"primaryKey"`     // SHA-256 hash of the token
	UserID    string    `gorm:"not null"`       // Associated user identifier
	Type      string    `gorm:"not null"`       // Token type (e.g., "access", "refresh", "email_verification")
	ExpiresAt time.Time `gorm:"not null"`       // Token expiration timestamp
	CreatedAt time.Time `gorm:"autoCreateTime"` // Token creation timestamp
	UpdatedAt time.Time `gorm:"autoUpdateTime"` // Last update timestamp
}

// TokenService defines token management operations.
// It provides methods for generating, validating, and managing tokens.
type TokenService interface {
	// GenerateToken creates a new cryptographically secure token for a user.
	GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error)

	// ValidateToken verifies a token's authenticity and returns its metadata.
	ValidateToken(ctx context.Context, plainToken, tokenType string) (*Token, error)

	// DeleteToken removes a specific token from the system.
	DeleteToken(ctx context.Context, plainToken string) error

	// DeleteAllTokens removes all tokens associated with a specific user.
	DeleteAllTokens(ctx context.Context, userID string) error
}

// Service implements TokenService using a repository.
type Service struct {
	repo TokenRepository // Token data access layer
}

// NewService creates a new token service with the given repository.
//
// Parameters:
//   - repo: Token repository for data access operations
//
// Returns:
//   - *Service: Initialized token service
//
// Example:
//
//	tokenService := token.NewService(tokenRepo)
//	token, err := tokenService.GenerateToken(ctx, userID, "access", time.Hour)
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
	bytes := make([]byte, 32)
	if _, err := r.Read(bytes); err != nil {
		return "", "", err
	}
	token := hex.EncodeToString(bytes)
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
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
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
	plainToken, hashedToken, err := generateToken(rand.Reader)
	if err != nil {
		return "", errors.NewHTTPError(500, "failed to generate token", err)
	}

	expiresAt := utils.AddDuration(expiresIn)
	token := &Token{
		ID:        hashedToken,
		UserID:    userID,
		Type:      tokenType,
		ExpiresAt: expiresAt,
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

	// Tokens are valid only if their expiry time is strictly in the future.
	// If ExpiresAt is in the past or exactly now, the token has expired.
	if !token.ExpiresAt.After(utils.NowUTC()) {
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
