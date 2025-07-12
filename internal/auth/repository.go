// Package auth provides data access layer functionality for user authentication in the Keplor Core API.
// It includes user persistence, retrieval, and management operations with proper database
// integration and context handling for secure user account management.
//
// The package is organized into the following components:
//   - Repository interface: Data access contract for user operations
//   - GORM implementation: Database-specific implementation using GORM
//   - User model: Database model for user storage
//   - CRUD operations: Create, read, update, and delete user operations
//
// Example usage:
//
//	userRepo := auth.NewUserRepository(db)
//	user, err := userRepo.FindByEmail(ctx, "user@example.com")
//	if err != nil {
//	    // Handle user retrieval error
//	}
//
// Dependencies:
//   - gorm.io/gorm: ORM for database operations
//   - github.com/google/uuid: UUID handling for user identifiers
//   - context: Context handling for timeout and cancellation
package auth

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRepository defines data access operations for user accounts.
// It provides methods for creating, finding, updating, and deleting user records
// in the database with proper context handling and error management.
type UserRepository interface {
	// Create saves a new user record to the database.
	Create(ctx context.Context, user *User) error

	// FindByEmail retrieves a user by their email address.
	FindByEmail(ctx context.Context, email string) (*User, error)

	// FindByID retrieves a user by their unique identifier.
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)

	// Update modifies an existing user record in the database.
	Update(ctx context.Context, user *User) error

	// Delete removes a user record from the database.
	Delete(ctx context.Context, user *User) error

	// FindByUsername retrieves a user by their username.
	FindByUsername(ctx context.Context, username string) (*User, error)
}

// NewUserRepository creates a new user repository with the given database connection.
// It initializes the repository with the provided database connection for user operations.
//
// Parameters:
//   - db: Database connection for user operations
//
// Returns:
//   - UserRepository: Initialized user repository
//
// Example:
//
//	userRepo := auth.NewUserRepository(db)
//	user, err := userRepo.FindByEmail(ctx, "user@example.com")
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// userRepository implements UserRepository using GORM.
// It provides database-specific implementation of user data access operations.
type userRepository struct {
	db *gorm.DB // Database connection for user operations
}

// Create saves a new user record to the database.
// It creates a new user record with all provided fields.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - user: User record to create
//
// Returns:
//   - error: Database error if creation fails, nil otherwise
func (r *userRepository) Create(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// FindByEmail retrieves a user by their email address.
// It locates a user record using the unique email address.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - email: Email address to search for
//
// Returns:
//   - *User: Found user record if exists
//   - error: Database error if retrieval fails, nil otherwise
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID retrieves a user by their unique identifier.
// It locates a user record using the UUID identifier.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - id: User UUID to search for
//
// Returns:
//   - *User: Found user record if exists
//   - error: Database error if retrieval fails, nil otherwise
func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update modifies an existing user record in the database.
// It updates the user record with any modified fields.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - user: User record to update
//
// Returns:
//   - error: Database error if update fails, nil otherwise
func (r *userRepository) Update(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// Delete removes a user record from the database.
// It permanently deletes the user record from the database.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - user: User record to delete
//
// Returns:
//   - error: Database error if deletion fails, nil otherwise
func (r *userRepository) Delete(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Delete(user).Error
}

// FindByUsername retrieves a user by their username.
// It locates a user record using the unique username.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - username: Username to search for
//
// Returns:
//   - *User: Found user record if exists
//   - error: Database error if retrieval fails, nil otherwise
func (r *userRepository) FindByUsername(ctx context.Context, username string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
