// Package token provides data access layer functionality for token management in the Keplor Core API.
// It includes token persistence, retrieval, and deletion operations with proper database
// integration and context handling for secure token storage and management.
//
// The package is organized into the following components:
//   - Repository interface: Data access contract for token operations
//   - GORM implementation: Database-specific implementation using GORM
//   - Token model: Database model for token storage
//   - CRUD operations: Create, read, update, and delete token operations
//
// Example usage:
//
//	tokenRepo := token.NewTokenRepository(db)
//	token, err := tokenRepo.Find(ctx, tokenHash, "access")
//	if err != nil {
//	    // Handle token retrieval error
//	}
//
// Dependencies:
//   - gorm.io/gorm: ORM for database operations
//   - context: Context handling for timeout and cancellation
package token

import (
	"context"

	"gorm.io/gorm"
)

// TokenRepository defines token data access operations.
// Provides methods for saving, finding, and deleting token records in the database.
type TokenRepository interface {
	// Delete a token by hash
	Delete(ctx context.Context, token string) error

	// Find a token by hash and type
	Find(ctx context.Context, token, tokenType string) (*Token, error)

	// Delete all tokens for a user
	DeleteAll(ctx context.Context, userID string) error

	// Delete all tokens of a type for a user
	DeleteAllOfType(ctx context.Context, userID, tokenType string) error

	// Save a token record
	Save(ctx context.Context, token *Token) error
}

// NewTokenRepository creates a new token repository with the given database connection.
//
// Parameters:
//   - db: Database connection for token operations
//
// Returns:
//   - TokenRepository: Initialized token repository
func NewTokenRepository(db *gorm.DB) TokenRepository {
	return &tokenRepository{db: db}
}

// tokenRepository implements TokenRepository using GORM.
// Provides database-specific implementation of token data access operations.
type tokenRepository struct {
	db *gorm.DB // Database connection for token operations
}

// DeleteAllOfType removes all tokens of a given type for a user.
func (r *tokenRepository) DeleteAllOfType(ctx context.Context, userID, tokenType string) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND type = ?", userID, tokenType).Delete(&Token{}).Error
}

// Delete removes a specific token from the database by its hash.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - token: Token hash to delete
//
// Returns:
//   - error: Database error if deletion fails, nil otherwise
func (r *tokenRepository) Delete(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).Where("id = ?", token).Delete(&Token{}).Error
}

// Find retrieves a token by its hash and type for validation.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - token: Token hash to find
//   - tokenType: Type of token to find
//
// Returns:
//   - *Token: Found token record if exists
//   - error: Database error if retrieval fails, nil otherwise
func (r *tokenRepository) Find(ctx context.Context, token, tokenType string) (*Token, error) {
	var t Token
	err := r.db.WithContext(ctx).Where("id = ? AND type = ?", token, tokenType).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// DeleteAll removes all tokens associated with a specific user.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - userID: User identifier whose tokens should be deleted
//
// Returns:
//   - error: Database error if deletion fails, nil otherwise
func (r *tokenRepository) DeleteAll(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&Token{}).Error
}

// Save stores a new token record in the database.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - token: Token record to save
//
// Returns:
//   - error: Database error if save fails, nil otherwise
func (r *tokenRepository) Save(ctx context.Context, token *Token) error {
	return r.db.WithContext(ctx).Save(token).Error
}
