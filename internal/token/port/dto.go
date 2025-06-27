package port

import (
	"time"

	"github.com/KeplorStudios/keplor-core/internal/common/errors"
)

// GenerateTokenRequest is the token generation payload.
type GenerateTokenRequest struct {
	// TokenType is the type of token to generate (e.g., "session", "reset", "verify").
	TokenType string `json:"token_type" validate:"required"`
	// ExpiresIn is the duration in seconds for the token to be valid.
	ExpiresIn int64 `json:"expires_in" validate:"required,min=60,max=31536000"` // 1 minute to 1 year
}

// Validate checks GenerateTokenRequest fields.
func (r *GenerateTokenRequest) Validate() error {
	if r.TokenType == "" {
		return &errors.ValidationError{Field: "TokenType", Message: "Token type is required"}
	}
	if r.ExpiresIn < 60 {
		return &errors.ValidationError{Field: "ExpiresIn", Message: "Token must be valid for at least 60 seconds"}
	}
	if r.ExpiresIn > 31536000 {
		return &errors.ValidationError{Field: "ExpiresIn", Message: "Token cannot be valid for more than 1 year"}
	}
	return nil
}

// GenerateTokenResponse after token generation.
type GenerateTokenResponse struct {
	// Token is the generated token string.
	Token string `json:"token"`
	// ExpiresAt is the timestamp when the token expires.
	ExpiresAt time.Time `json:"expires_at"`
	// TokenType is the type of the generated token.
	TokenType string `json:"token_type"`
}

// ValidateTokenRequest is the token validation payload.
type ValidateTokenRequest struct {
	// Token is the token to validate.
	Token string `json:"token" validate:"required"`
	// TokenType is the expected type of the token.
	TokenType string `json:"token_type" validate:"required"`
}

// Validate checks ValidateTokenRequest fields.
func (r *ValidateTokenRequest) Validate() error {
	if r.Token == "" {
		return &errors.ValidationError{Field: "Token", Message: "Token is required"}
	}
	if r.TokenType == "" {
		return &errors.ValidationError{Field: "TokenType", Message: "Token type is required"}
	}
	return nil
}

// ValidateTokenResponse after token validation.
type ValidateTokenResponse struct {
	// Valid indicates if the token is valid.
	Valid bool `json:"valid"`
	// UserID is the user ID associated with the token (if valid).
	UserID string `json:"user_id,omitempty"`
	// ExpiresAt is the timestamp when the token expires (if valid).
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	// TokenType is the type of the token (if valid).
	TokenType string `json:"token_type,omitempty"`
}

// DeleteTokenRequest is the token deletion payload.
type DeleteTokenRequest struct {
	// Token is the token to delete.
	Token string `json:"token" validate:"required"`
}

// Validate checks DeleteTokenRequest fields.
func (r *DeleteTokenRequest) Validate() error {
	if r.Token == "" {
		return &errors.ValidationError{Field: "Token", Message: "Token is required"}
	}
	return nil
}

// DeleteTokenResponse after token deletion.
type DeleteTokenResponse struct {
	// Success indicates if the token was successfully deleted.
	Success bool `json:"success"`
	// Message provides additional information about the operation.
	Message string `json:"message"`
}

// DeleteAllTokensRequest is the request to delete all tokens for a user.
type DeleteAllTokensRequest struct {
	// UserID is the user ID whose tokens should be deleted.
	UserID string `json:"user_id" validate:"required"`
}

// Validate checks DeleteAllTokensRequest fields.
func (r *DeleteAllTokensRequest) Validate() error {
	if r.UserID == "" {
		return &errors.ValidationError{Field: "UserID", Message: "User ID is required"}
	}
	return nil
}

// DeleteAllTokensResponse after deleting all user tokens.
type DeleteAllTokensResponse struct {
	// Success indicates if the operation was successful.
	Success bool `json:"success"`
	// Message provides additional information about the operation.
	Message string `json:"message"`
}
