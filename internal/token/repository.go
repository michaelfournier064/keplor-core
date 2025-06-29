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
// It provides methods for saving, finding, and deleting token records
// in the database with proper context handling and error management.
type TokenRepository interface {
	// Delete removes a specific token from the database by its hash.
	Delete(ctx context.Context, token string) error

	// Find retrieves a token by its hash and type for validation.
	Find(ctx context.Context, token, tokenType string) (*Token, error)

	// DeleteAll removes all tokens associated with a specific user.
	DeleteAll(ctx context.Context, userID string) error

	// Save stores a new token record in the database.
	Save(ctx context.Context, token *Token) error
}

// NewTokenRepository creates a new token repository with the given database connection.
// It initializes the repository with the provided database connection for token operations.
//
// Parameters:
//   - db: Database connection for token operations
//
// Returns:
//   - TokenRepository: Initialized token repository
//
// Example:
//
//	tokenRepo := token.NewTokenRepository(db)
//	token, err := tokenRepo.Find(ctx, tokenHash, "access")
func NewTokenRepository(db *gorm.DB) TokenRepository {
	return &tokenRepository{db: db}
}

// tokenRepository implements TokenRepository using GORM.
// It provides database-specific implementation of token data access operations.
type tokenRepository struct {
	db *gorm.DB // Database connection for token operations
}

// Delete removes a specific token from the database by its hash.
// It uses the token hash to locate and delete the token record.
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
// It locates a token record using both the hash and type for precise identification.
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
// It deletes all token records for the specified user ID.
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
// It creates or updates a token record in the database.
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
