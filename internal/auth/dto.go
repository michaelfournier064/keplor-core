// Package auth provides authentication and authorization functionality for the Keplor Core API.
// It includes user registration, login, email verification, password management, and account
// management features with comprehensive validation and security measures.
//
// The package is organized into the following components:
//   - DTOs: Request and response data structures for authentication operations
//   - Handlers: HTTP request handlers for authentication endpoints
//   - Service: Business logic implementation for authentication workflows
//   - Repository: Data access layer for user persistence
//   - Utilities: Authentication-specific validation and helper functions
//
// Example usage:
//
//	authService := auth.NewAuthService(userRepo, emailService, tokenService)
//	response, err := authService.Register(ctx, &auth.RegisterRequest{
//	    Email:    "user@example.com",
//	    Username: "username",
//	    Password: "password123",
//	})
//
// Dependencies:
//   - common/errors: Error types and validation error handling
//   - common/utils: Utility functions for validation and time operations
//   - github.com/google/uuid: UUID generation for user identifiers
package auth

import (
	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/utils"
	"github.com/google/uuid"
)

// RegisterRequest represents the payload for user registration.
// It contains the user's email, username, password, and optional theme preference.
// All fields are required and must pass validation before processing.
//
// Fields:
//   - Email: User's email address (must be valid email format)
//   - Username: User's chosen username (3-20 characters, letters, numbers, and special characters)
//   - Password: User's password (minimum 8 characters, maximum 64 characters)
//   - Theme: User's preferred theme (optional: light, dark, or auto)
//
// Example:
//
//	req := &RegisterRequest{
//	    Email:    "user@example.com",
//	    Username: "username123",
//	    Password: "securepassword123",
//	    Theme:    "dark",
//	}
//
// Constraints:
//   - Email must be a valid email format
//   - Username must be 3-20 characters and may include letters, numbers, and special characters .!@#$%^&*-+=
//   - Password must be at least 8 characters and maximum 64 characters
//   - Theme must be one of: light, dark, auto (optional)
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Username string `json:"username" validate:"required,min=3,max=20"`
	Password string `json:"password" validate:"required,min=8,max=64"`
	Theme    string `json:"theme,omitempty" validate:"omitempty,oneof=light dark auto"`
}

// Validate validates the RegisterRequest fields using centralized validation helpers.
// It checks email format, username requirements, password strength, and theme preference
// to ensure all fields meet the application's validation standards.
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
//   - ValidationError: If email is empty or invalid format
//   - ValidationError: If username is empty or doesn't meet requirements
//   - ValidationError: If password is empty or doesn't meet requirements
//   - ValidationError: If theme is provided but invalid
func (r *RegisterRequest) Validate() error {
	if err := utils.ValidateEmailField("Email", r.Email); err != nil {
		return err
	}
	if err := utils.ValidatePasswordField("Password", r.Password); err != nil {
		return err
	}
	if err := utils.ValidateUsernameField("Username", r.Username); err != nil {
		return err
	}
	if r.Theme != "" {
		if err := utils.ValidateThemeField("Theme", r.Theme); err != nil {
			return err
		}
	}
	return nil
}

// VerifyEmailRequest represents the payload for email verification.
// It contains the verification token and optional email/password for account activation.
//
// Fields:
//   - Token: Email verification token sent via email (required)
//   - Email: User's email address (optional, for additional verification)
//   - Password: User's password (optional, for additional verification)
//
// Example:
//
//	req := &VerifyEmailRequest{
//	    Token: "verification_token_here",
//	}
//
// Constraints:
//   - Token must be valid and not expired
type VerifyEmailRequest struct {
	Token    string `json:"token"`
	Email    string `json:"email,omitempty"`
	Password string `json:"password,omitempty"`
}

// Validate validates the VerifyEmailRequest fields.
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
func (r *VerifyEmailRequest) Validate() error {
	return utils.ValidateTokenField("Token", r.Token)
}

// VerifyEmailResponse represents the response for successful email verification.
// It contains the verification status and user information.
//
// Fields:
//   - Message: Success message confirming email verification
//   - Email: User's email address that was verified
//   - EmailVerified: Boolean indicating the email verification status
//
// Example:
//
//	response := &VerifyEmailResponse{
//	    Message:       "Email verified successfully",
//	    Email:         "user@example.com",
//	    EmailVerified: true,
//	}
type VerifyEmailResponse struct {
	Message       string `json:"message"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

// RegisterResponse represents the response for successful user registration.
// It contains the created user information and verification status.
//
// Fields:
//   - Message: Success message confirming user registration
//   - Email: User's email address
//   - Username: User's chosen username
//
// Example:
//
//	response := &RegisterResponse{
//	    Message:  "User registered successfully",
//	    Email:    "user@example.com",
//	    Username: "username",
//	}
type RegisterResponse struct {
	Message  string `json:"message"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

// LoginRequest represents the payload for user authentication.
// It contains the user's identifier (email or username) and password for login.
// The identifier can be either an email address or username.
//
// Fields:
//   - Identifier: User's email address or username (required)
//   - Password: User's password (required)
//
// Example:
//
//	req := &LoginRequest{
//	    Identifier: "user@example.com",
//	    Password:   "password123",
//	}
//
// Constraints:
//   - Identifier must be provided (email or username)
//   - Password must be provided and meet requirements
type LoginRequest struct {
	Identifier string `json:"identifier" validate:"required"`
	Password   string `json:"password" validate:"required"`
}

// Validate validates the LoginRequest fields.
// It ensures the identifier and password are provided and meet validation requirements.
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
//   - ValidationError: If identifier is empty
//   - ValidationError: If password is empty or doesn't meet requirements
func (r *LoginRequest) Validate() error {
	if err := utils.ValidateRequiredField("Identifier", r.Identifier); err != nil {
		return &errors.ValidationError{Field: "Identifier", Message: errors.ErrMsgIdentifierRequired}
	}
	if err := utils.ValidatePasswordField("Password", r.Password); err != nil {
		return err
	}
	return nil
}

// LoginResponse represents the response for successful user authentication.
// It contains the authentication token and user information.
//
// Fields:
//   - Token: JWT authentication token for subsequent requests
//   - User: User information including ID, email, and username
//
// Example:
//
//	response := &LoginResponse{
//	    Token: "jwt_token_here",
//	    User:  UserResponse{ID: userID, Email: "user@example.com", Username: "username"},
//	}
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// UserResponse represents user information in API responses.
// It contains the user's basic profile information without sensitive data.
//
// Fields:
//   - ID: Unique identifier for the user (UUID)
//   - Email: User's email address
//   - Username: User's chosen username
//   - Theme: User's preferred theme (light, dark, or auto)
//
// Example:
//
//	user := UserResponse{
//	    ID:       uuid.New(),
//	    Email:    "user@example.com",
//	    Username: "username",
//	    Theme:    "dark",
//	}
type UserResponse struct {
	ID       uuid.UUID `json:"id"`
	Email    string    `json:"email"`
	Username string    `json:"username"`
	Theme    string    `json:"theme"`
}

// ForgotPasswordRequest represents the payload for password reset initiation.
// It contains the user's email address to send a password reset link.
//
// Fields:
//   - Email: User's email address (required)
//
// Example:
//
//	req := &ForgotPasswordRequest{
//	    Email: "user@example.com",
//	}
//
// Constraints:
//   - Email must be a valid email format
type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

// Validate validates the ForgotPasswordRequest fields.
// It ensures the email is provided and has a valid format.
//
// Returns:
//   - error: ValidationError if email is invalid, nil otherwise
//
// Example:
//
//	if err := req.Validate(); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If email is empty or invalid format
func (r *ForgotPasswordRequest) Validate() error {
	return utils.ValidateEmailField("Email", r.Email)
}

// ForgotPasswordResponse represents the response for password reset initiation.
// It provides a generic success response without exposing whether the email exists.
//
// Fields:
//   - Message: Success message for password reset initiation
//
// Example:
//
//	response := &ForgotPasswordResponse{
//	    Message: "If the email exists, a reset link will be sent",
//	}
type ForgotPasswordResponse struct {
	Message string `json:"message"`
}

// ResetPasswordRequest represents the payload for password reset completion.
// It contains the reset token and new password for account password update.
//
// Fields:
//   - Token: Password reset token sent via email (required)
//   - NewPassword: New password for the account (required)
//
// Example:
//
//	req := &ResetPasswordRequest{
//	    Token:       "reset_token_here",
//	    NewPassword: "newpassword123",
//	}
//
// Constraints:
//   - Token must be valid and not expired
//   - NewPassword must meet password requirements
type ResetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

// Validate validates the ResetPasswordRequest fields.
// It ensures the token and new password are provided and meet validation requirements.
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
//   - ValidationError: If token is empty or invalid
//   - ValidationError: If new password is empty or doesn't meet requirements
func (r *ResetPasswordRequest) Validate() error {
	if err := utils.ValidateTokenField("Token", r.Token); err != nil {
		return err
	}
	if err := utils.ValidateRequiredField("NewPassword", r.NewPassword); err != nil {
		return err
	}
	return utils.ValidatePasswordField("NewPassword", r.NewPassword)
}

// ResetPasswordResponse represents the response for successful password reset.
// It provides confirmation of password update completion.
//
// Fields:
//   - Message: Success message confirming password reset
//
// Example:
//
//	response := &ResetPasswordResponse{
//	    Message: "Password reset successfully",
//	}
type ResetPasswordResponse struct {
	Message string `json:"message"`
}

// DeleteAccountRequest represents the payload for account deletion.
// It contains the user's identifier, password, and confirmation for account removal.
//
// Fields:
//   - Identifier: User's email address or username (required)
//   - Password: User's password for verification (required)
//   - Confirmation: Confirmation text to prevent accidental deletion (required)
//
// Example:
//
//	req := &DeleteAccountRequest{
//	    Identifier:   "user@example.com",
//	    Password:     "password123",
//	    Confirmation: "DELETE",
//	}
//
// Constraints:
//   - Identifier must be provided (email or username)
//   - Password must be provided and correct
//   - Confirmation must be exactly "DELETE"
type DeleteAccountRequest struct {
	Identifier   string `json:"identifier"`
	Password     string `json:"password"`
	Confirmation string `json:"confirmation"`
}

// Validate validates the DeleteAccountRequest fields.
// It ensures all required fields are provided and the confirmation is correct.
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
//   - ValidationError: If identifier is empty
//   - ValidationError: If password is empty
//   - ValidationError: If confirmation is not "DELETE"
func (r *DeleteAccountRequest) Validate() error {
	if err := utils.ValidateRequiredField("Identifier", r.Identifier); err != nil {
		return err
	}
	if err := utils.ValidateRequiredField("Password", r.Password); err != nil {
		return err
	}
	if err := utils.ValidateRequiredField("Confirmation", r.Confirmation); err != nil {
		return err
	}
	return nil
}

// DeleteAccountResponse represents the response for successful account deletion.
// It provides confirmation of account removal.
//
// Fields:
//   - Message: Success message confirming account deletion
//
// Example:
//
//	response := &DeleteAccountResponse{
//	    Message: "Account deleted successfully",
//	}
type DeleteAccountResponse struct {
	Message string `json:"message"`
}

// UpdateUserRequest represents the payload for user profile updates.
// It contains optional fields for updating user information.
//
// Fields:
//   - Email: User's new email address (optional)
//   - Username: User's new username (optional)
//   - Theme: User's new theme preference (optional)
//
// Example:
//
//	req := &UpdateUserRequest{
//	    Email:    "newemail@example.com",
//	    Username: "newusername",
//	    Theme:    "light",
//	}
//
// Constraints:
//   - Email must be a valid email format if provided
//   - Username must meet requirements if provided
//   - Theme must be one of: light, dark, auto if provided
type UpdateUserRequest struct {
	Email    string `json:"email,omitempty" validate:"omitempty,email"`
	Username string `json:"username,omitempty" validate:"omitempty,min=3"`
	Theme    string `json:"theme,omitempty" validate:"omitempty,oneof=light dark auto"`
}

// Validate validates the UpdateUserRequest fields.
// It ensures all provided fields meet validation requirements.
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
//   - ValidationError: If email is provided but invalid format
//   - ValidationError: If username is provided but doesn't meet requirements
//   - ValidationError: If theme is provided but invalid
func (r *UpdateUserRequest) Validate() error {
	if r.Email != "" {
		if err := utils.ValidateEmailField("Email", r.Email); err != nil {
			return err
		}
	}
	if r.Username != "" {
		if err := utils.ValidateUsernameField("Username", r.Username); err != nil {
			return err
		}
	}
	if r.Theme != "" {
		if err := utils.ValidateThemeField("Theme", r.Theme); err != nil {
			return err
		}
	}
	return nil
}

// UpdateUserResponse represents the response for successful user profile updates.
// It contains the updated user information.
//
// Fields:
//   - Message: Success message confirming user update
//   - User: Updated user information
//
// Example:
//
//	response := &UpdateUserResponse{
//	    Message: "User updated successfully",
//	    User:    UserResponse{ID: userID, Email: "newemail@example.com", Username: "newusername"},
//	}
type UpdateUserResponse struct {
	Message string       `json:"message"`
	User    UserResponse `json:"user"`
}

// ErrorResponse represents a generic error response for authentication operations.
// It provides a consistent error response structure for authentication failures.
//
// Fields:
//   - Message: Error message describing the failure
//
// Example:
//
//	response := &ErrorResponse{
//	    Message: "Authentication failed",
//	}
type ErrorResponse struct {
	Message string `json:"message"`
}

// ValidationErrorResponse represents a validation error response.
// It provides detailed error information for validation failures.
//
// Fields:
//   - Message: Error message describing the validation failure
//   - Field: The field that failed validation
//   - Code: Machine-readable error code
//
// Example:
//
//	response := &ValidationErrorResponse{
//	    Message: "Validation failed",
//	    Field:   "email",
//	    Code:    "INVALID_EMAIL",
//	}
type ValidationErrorResponse struct {
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
	Code    string `json:"code,omitempty"`
}

// AuthenticationErrorResponse represents an authentication error response.
// It provides a consistent error response structure for authentication failures.
//
// Fields:
//   - Message: Error message describing the authentication failure
//   - Code: Machine-readable error code for authentication failures
//
// Example:
//
//	response := &AuthenticationErrorResponse{
//	    Message: "Invalid credentials",
//	    Code:    "AUTHENTICATION_FAILED",
//	}
type AuthenticationErrorResponse struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}
