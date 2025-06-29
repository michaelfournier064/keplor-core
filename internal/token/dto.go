// Package token provides data transfer objects (DTOs) for token-related operations.
// It includes request and response structures for token generation, validation, and management.
//
// The package is organized into the following components:
//   - Request DTOs: Structures for incoming token operation requests
//   - Response DTOs: Structures for token operation responses
//   - Validation: Request validation logic and error handling
//
// Example usage:
//
//	req := &GenerateTokenRequest{
//	    TokenType: "access",
//	    ExpiresIn: 3600,
//	}
//	if err := req.Validate(); err != nil {
//	    // Handle validation error
//	}
//
// Dependencies:
//   - common/errors: Error types and validation error handling
//   - common/utils: Utility functions for validation and time operations
//   - time: Time operations for token expiration
package token

import (
	"time"

	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/utils"
)

// GenerateTokenRequest represents a request to generate a new token.
// It contains the token type and expiration duration.
//
// Fields:
//   - TokenType: The type of token to generate (required)
//   - ExpiresIn: Duration in seconds until the token expires (required)
//
// Example:
//
//	req := &GenerateTokenRequest{
//	    TokenType: "access",
//	    ExpiresIn: 3600, // 1 hour
//	}
//
// Constraints:
//   - TokenType must be provided and valid
//   - ExpiresIn must be between 60 and 31536000 seconds
type GenerateTokenRequest struct {
	TokenType string `json:"token_type" validate:"required"`
	ExpiresIn int64  `json:"expires_in" validate:"required,min=60,max=31536000"`
}

// Validate validates the GenerateTokenRequest fields.
// It ensures the token type is valid and expires_in is positive.
//
// Returns:
//   - error: ValidationError if any field fails validation, nil otherwise
//
// Example:
//
//	if err := req.Validate(); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If token type is empty or invalid
//   - ValidationError: If expires_in is less than or equal to zero
func (r *GenerateTokenRequest) Validate() error {
	if err := utils.ValidateRequiredField("TokenType", r.TokenType); err != nil {
		return err
	}
	if r.ExpiresIn <= 0 {
		return &errors.ValidationError{
			Field:   "ExpiresIn",
			Message: errors.ErrMsgInvalidExpiresIn,
		}
	}
	return nil
}

// GenerateTokenResponse represents the response for successful token generation.
// It contains the generated token, expiration time, and token type.
//
// Fields:
//   - Token: The generated token string
//   - ExpiresAt: Expiration time of the token
//   - TokenType: The type of token generated
//
// Example:
//
//	response := &GenerateTokenResponse{
//	    Token:     "generated_token_here",
//	    ExpiresAt: time.Now().Add(time.Hour),
//	    TokenType: "access",
//	}
type GenerateTokenResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	TokenType string    `json:"token_type"`
}

// ValidateTokenRequest represents a request to validate a token.
// It contains the token string to be validated.
//
// Fields:
//   - Token: The token string to validate (required)
//
// Example:
//
//	req := &ValidateTokenRequest{
//	    Token: "token_to_validate",
//	}
//
// Constraints:
//   - Token must be provided and valid
type ValidateTokenRequest struct {
	Token     string `json:"token" validate:"required"`
	TokenType string `json:"token_type" validate:"required"`
}

// Validate validates the ValidateTokenRequest fields.
// It ensures the token is provided and valid.
//
// Returns:
//   - error: ValidationError if token is invalid, nil otherwise
//
// Example:
//
//	if err := req.Validate(); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If token is empty or invalid
func (r *ValidateTokenRequest) Validate() error {
	if err := utils.ValidateTokenField("Token", r.Token); err != nil {
		return err
	}
	if err := utils.ValidateRequiredField("TokenType", r.TokenType); err != nil {
		return &errors.ValidationError{Field: "TokenType", Message: errors.ErrMsgInvalidTokenType}
	}
	return nil
}

// ValidateTokenResponse represents the response for successful token validation.
// It contains the validation status and token information.
//
// Fields:
//   - Valid: Boolean indicating if the token is valid
//   - TokenType: The type of token validated
//   - ExpiresAt: Expiration time of the token
//
// Example:
//
//	response := &ValidateTokenResponse{
//	    Valid:     true,
//	    TokenType: "access",
//	    ExpiresAt: time.Now().Add(time.Hour),
//	}
type ValidateTokenResponse struct {
	Valid     bool      `json:"valid"`
	UserID    string    `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	TokenType string    `json:"token_type"`
}

// DeleteTokenRequest represents a request to delete a specific token.
// It contains the token string to be deleted from the system.
//
// Fields:
//   - Token: The token string to delete (required)
//
// Example:
//
//	req := &DeleteTokenRequest{
//	    Token: "token_to_delete",
//	}
//
// Constraints:
//   - Token must be provided and valid
type DeleteTokenRequest struct {
	Token string `json:"token" validate:"required"`
}

// Validate validates the DeleteTokenRequest fields.
// It ensures the token is provided and valid.
//
// Returns:
//   - error: ValidationError if token is invalid, nil otherwise
//
// Example:
//
//	if err := req.Validate(); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If token is empty or invalid
func (r *DeleteTokenRequest) Validate() error {
	return utils.ValidateTokenField("Token", r.Token)
}

// DeleteTokenResponse represents a response from deleting a token.
// It provides confirmation of successful token deletion.
//
// Fields:
//   - Message: Confirmation message for token deletion
//
// Example:
//
//	response := &DeleteTokenResponse{
//	    Message: "Token deleted successfully",
//	}
type DeleteTokenResponse struct {
	Message string `json:"message"`
}

// DeleteAllTokensRequest represents a request to delete all tokens for a user.
// It contains the user identifier for bulk token deletion.
//
// Fields:
//   - UserID: The user identifier whose tokens should be deleted (required)
//
// Example:
//
//	req := &DeleteAllTokensRequest{
//	    UserID: "user_123",
//	}
//
// Constraints:
//   - UserID must be provided and valid
type DeleteAllTokensRequest struct {
	UserID string `json:"user_id" validate:"required"`
}

// Validate validates the DeleteAllTokensRequest fields.
// It ensures the user ID is provided and valid.
//
// Returns:
//   - error: ValidationError if user ID is invalid, nil otherwise
//
// Example:
//
//	if err := req.Validate(); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If user ID is empty or invalid
func (r *DeleteAllTokensRequest) Validate() error {
	return utils.ValidateRequiredField("UserID", r.UserID)
}

// DeleteAllTokensResponse represents the response for successful deletion of all tokens.
// It provides confirmation of bulk token deletion.
//
// Fields:
//   - Message: Confirmation message for bulk token deletion
//
// Example:
//
//	response := &DeleteAllTokensResponse{
//	    Message: "All tokens deleted successfully",
//	}
type DeleteAllTokensResponse struct {
	Message string `json:"message"`
}

// TokenErrorResponse represents an error response for token operations.
// It provides a consistent error response structure for token failures.
//
// Fields:
//   - Message: Error message describing the failure
//   - Code: Machine-readable error code for token failures
//
// Example:
//
//	response := &TokenErrorResponse{
//	    Message: "Token validation failed",
//	    Code:    "TOKEN_INVALID",
//	}
type TokenErrorResponse struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

// TokenValidationErrorResponse represents a token validation error response.
// It provides detailed error information for token validation failures.
//
// Fields:
//   - Message: Error message describing the validation failure
//   - Field: The field that failed validation
//   - Code: Machine-readable error code
//
// Example:
//
//	response := &TokenValidationErrorResponse{
//	    Message: "Token validation failed",
//	    Field:   "token",
//	    Code:    "TOKEN_EXPIRED",
//	}
type TokenValidationErrorResponse struct {
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
	Code    string `json:"code,omitempty"`
}
