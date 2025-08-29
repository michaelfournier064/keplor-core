// Package auth provides authentication and authorization functionality for the Keplor Core API.
// It includes user registration, login, email verification, password management, and account
// management features with comprehensive validation and security measures.
//
// The package is organized into the following components:
//   - Service: Business logic implementation for authentication workflows
//   - Repository: Data access layer for user persistence
//   - DTOs: Request and response data structures for authentication operations
//   - Handlers: HTTP request handlers for authentication endpoints
//   - User model: Database model for user accounts
//
// Example usage:
//
//	authService := auth.NewAuthService(userRepo, emailService, tokenService)
//	user, err := authService.Register(ctx, &auth.RegisterRequest{
//	    Email:    "user@example.com",
//	    Username: "username",
//	    Password: "password123",
//	})
//
// Dependencies:
//   - common/errors: Error types and HTTP error handling
//   - common/utils: Utility functions for validation and time operations
//   - internal/email: Email service for verification and notifications
//   - internal/token: Token service for secure operations
//   - github.com/google/uuid: UUID generation for user identifiers
//   - golang.org/x/crypto/bcrypt: Password hashing for security
package auth

import (
	"context"
	stderrors "errors"
	"log"
	"net/http"
	"time"

	emailCommon "github.com/KeplorStudios/keplor-core/common/email"
	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/utils"
	"github.com/KeplorStudios/keplor-core/internal/email"
	"github.com/KeplorStudios/keplor-core/internal/token"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrEmptyPassword is returned when a provided password was empty.
	ErrEmptyPassword = stderrors.New("password cannot be empty")
	// ErrMissingCredentials is returned when required credentials are not supplied.
	ErrMissingCredentials = stderrors.New("missing credentials")
	// ErrUserNotFound is returned when a requested user record does not exist.
	ErrUserNotFound = stderrors.New("user not found")
	// ErrPasswordMismatch is returned when a password comparison fails.
	ErrPasswordMismatch = stderrors.New("password mismatch")
	// ErrEmailNotVerified is returned when an email has not been verified yet.
	ErrEmailNotVerified = stderrors.New("email not verified")
)

// User represents a system user account with all necessary fields for authentication
// and account management. GORM tags are included since this struct is used directly
// as the persistence model for database operations.
type User struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"` // Unique user identifier
	Email         string    `gorm:"uniqueIndex;not null"`                           // User's email address (unique)
	Username      string    `gorm:"uniqueIndex;not null"`                           // User's chosen username (unique)
	Password      string    `gorm:"not null"`                                       // Hashed password for authentication
	CreatedAt     time.Time `gorm:"autoCreateTime"`                                 // Account creation timestamp
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`                                 // Last update timestamp
	EmailVerified bool      `gorm:"not null"`                                       // Email verification status
}

// Service handles all authentication and user management business logic.
// It coordinates between the data access layer (repositories) and external services
// like email and token management to provide a complete authentication system.
type Service struct {
	userRepo UserRepository              // User data access layer
	emailSvc email.EmailServiceInterface // Email service for notifications
	tokenSvc token.TokenService          // Token service for secure operations
}

// StoreContactMessage saves a contact message to the database for tracking/support.
func (s *Service) StoreContactMessage(ctx context.Context, name, email, subject, body string) error {
	// Example: Save to OutboxEmail for tracking (or create a new ContactMessage model)
	// You may want to create a dedicated table/model for contact messages
	return s.emailSvc.SendPlainEmail(ctx, "social@keplorstudios.com", "[Contact] "+subject, "From: "+name+" <"+email+">\n\n"+body)
}

// SendContactEmail sends a contact email from the user's email to social@keplorstudios.com.
func (s *Service) SendContactEmail(ctx context.Context, fromEmail, toEmail, subject, body string) error {
	// Use SendPlainEmail to send the email
	return s.emailSvc.SendPlainEmail(ctx, toEmail, subject, body)
}

// NewAuthService creates a new authentication service with all required dependencies.
// It initializes the service with user repository, email service, and token service
// to handle all authentication-related operations.
func NewAuthService(userRepo UserRepository, emailSvc email.EmailServiceInterface, tokenSvc token.TokenService) *Service {
	return &Service{
		userRepo: userRepo,
		emailSvc: emailSvc,
		tokenSvc: tokenSvc,
	}
}

// Register creates a new user account with the provided information.
// It validates the registration request, hashes the password, creates the user record,
// and sends a verification email. The user account is created but email verification
// is required before login is allowed.
func (s *Service) Register(ctx context.Context, req *RegisterRequest) (*User, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.NewHTTPError(400, "Invalid registration request", err)
	}

	// Hash the password using bcrypt for secure storage
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.NewHTTPError(500, "Password hashing failed", err)
	}

	// Create user record with current timestamp
	currentTime := utils.NowUTC()
	user := &User{
		Email:         req.Email,
		Username:      req.Username,
		Password:      string(hashedPassword),
		CreatedAt:     currentTime,
		UpdatedAt:     currentTime,
		EmailVerified: false, // Email verification required before login
	}

	// Save user to database
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, errors.NewHTTPError(500, "User creation failed", err)
	}

	// Send welcome email
	if err := s.emailSvc.SendWelcomeEmail(ctx, user.Email, user.Username); err != nil {
		// Log the error but don't fail registration for welcome email (non-critical)
		log.Printf("Welcome email failed: %v", err)
	}

	// Generate verification token and send email using centralized template
	emailTemplate, _ := emailCommon.GetEmailTemplate("email-verification")
	if err := s.emailSvc.SendTokenEmail(ctx, user.ID.String(), user.Email, emailTemplate.TokenType, emailTemplate.Subject, emailTemplate.Body, emailTemplate.ExpiresIn); err != nil {
		return user, errors.NewHTTPError(500, "Failed to send verification email", err)
	}

	return user, nil
}

// Authenticate validates user credentials and returns the authenticated user.
// It supports login with either email or username, verifies the password hash,
// and ensures the email has been verified before allowing authentication.
func (s *Service) Authenticate(ctx context.Context, identifier, password string) (*User, error) {
	if identifier == "" || password == "" {
		return nil, errors.NewHTTPError(400, "Identifier and password are required", nil)
	}

	// Find user by email or username
	var user *User
	var err error
	if utils.IsValidEmail(identifier) {
		user, err = s.userRepo.FindByEmail(ctx, identifier)
	} else {
		user, err = s.userRepo.FindByUsername(ctx, identifier)
	}

	if err != nil {
		return nil, errors.NewHTTPError(500, "Internal error", err)
	}
	if user == nil {
		return nil, errors.NewHTTPError(401, "Invalid credentials", nil)
	}

	// Verify password hash
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.NewHTTPError(401, "Invalid credentials", nil)
	}

	// Ensure email is verified before allowing login
	if !user.EmailVerified {
		return nil, errors.NewHTTPError(401, "Email not verified", nil)
	}

	return user, nil
}

// ForgotPassword initiates the password reset process for a user.
// It sends a password reset email if the user exists, but does not reveal
// whether the email exists or not for security reasons.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return errors.NewHTTPError(500, "Failed to find user", err)
	}
	if user == nil {
		// Don't reveal if user exists or not
		return nil
	}

	// Generate reset token and send email using centralized template
	emailTemplate, _ := emailCommon.GetEmailTemplate("password-reset")
	return s.emailSvc.SendTokenEmail(ctx, user.ID.String(), user.Email, emailTemplate.TokenType, emailTemplate.Subject, emailTemplate.Body, emailTemplate.ExpiresIn)
}

// VerifyEmail verifies a user's email address using a verification token.
// It validates the token, marks the email as verified, and sends a confirmation email.
func (s *Service) VerifyEmail(ctx context.Context, req *VerifyEmailRequest) (*VerifyEmailResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "Invalid verify email request", err)
	}

	// Validate the verification token
	tokenResult, err := s.tokenSvc.ValidateToken(ctx, req.Token, "email-verification")
	if err != nil {
		return nil, errors.NewHTTPError(http.StatusUnauthorized, "Invalid or expired token", err)
	}

	// Parse user ID from token
	userID, err := uuid.Parse(tokenResult.UserID)
	if err != nil {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "Invalid user ID in token", err)
	}

	// Find and update user
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, errors.NewHTTPError(http.StatusInternalServerError, "Failed to find user", err)
	}
	if user == nil {
		return nil, errors.NewHTTPError(http.StatusNotFound, "User not found", nil)
	}

	// Mark email as verified
	user.EmailVerified = true
	user.UpdatedAt = utils.NowUTC()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, errors.NewHTTPError(http.StatusInternalServerError, "Failed to update user", err)
	}

	// Send confirmation email using template
	if err := s.emailSvc.SendEmailVerificationSuccessEmail(ctx, user.Email); err != nil {
		return nil, errors.NewHTTPError(http.StatusInternalServerError, "Failed to send verification success email", err)
	}

	// Delete the used email verification token
	_ = s.tokenSvc.DeleteToken(ctx, req.Token)

	return &VerifyEmailResponse{
		Email:         user.Email,
		EmailVerified: true,
	}, nil
}

// ResetPassword resets a user's password using a reset token.
// It validates the token, updates the password hash, and sends a confirmation email.
func (s *Service) ResetPassword(ctx context.Context, req *ResetPasswordRequest) error {
	// Validate the reset token
	tokenResult, err := s.tokenSvc.ValidateToken(ctx, req.Token, "password-reset")
	if err != nil {
		return errors.NewHTTPError(http.StatusUnauthorized, "Invalid or expired token", err)
	}

	// Hash the new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "Password hashing failed", err)
	}

	// Parse user ID and find user
	userID, err := uuid.Parse(tokenResult.UserID)
	if err != nil {
		return errors.NewHTTPError(http.StatusBadRequest, "Invalid user ID in token", err)
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "Failed to find user", err)
	}
	if user == nil {
		return errors.NewHTTPError(http.StatusNotFound, "User not found", nil)
	}

	// Update password and timestamp
	user.Password = string(hashedPassword)
	user.UpdatedAt = utils.NowUTC()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "Failed to update user password", err)
	}

	// Send confirmation email using template
	if err := s.emailSvc.SendPasswordResetSuccessEmail(ctx, user.Email); err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "Failed to send password reset success email", err)
	}

	// Delete the used token
	return s.tokenSvc.DeleteToken(ctx, req.Token)
}

// UpdateUser updates a user's information (email and/or username and/or password).
// It validates the changes and ensures data integrity while updating the record.
func (s *Service) UpdateUser(ctx context.Context, userID uuid.UUID, req *UpdateUserRequest) (*User, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "Invalid update user request", err)
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, errors.NewHTTPError(http.StatusInternalServerError, "Failed to find user", err)
	}
	if user == nil {
		return nil, errors.NewHTTPError(http.StatusNotFound, "User not found", nil)
	}

	// Check for unchanged fields and return error if any are the same
	if (req.Email != "" && req.Email == user.Email) && (req.Username != "" && req.Username == user.Username) && (req.Password != "" && bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) == nil) {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "No changes detected", nil)
	}

	if req.Email != "" && req.Email == user.Email {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "New email is the same as the current email", nil)
	}
	if req.Username != "" && req.Username == user.Username {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "New username is the same as the current username", nil)
	}
	if req.Password != "" {
		// Compare hashed password
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err == nil {
			return nil, errors.NewHTTPError(http.StatusBadRequest, "New password is the same as the current password", nil)
		}
	}

	// Update fields if provided
	if req.Email != "" {
		user.Email = req.Email
		user.EmailVerified = false
		// Generate verification token and send email using centralized template
		emailTemplate, _ := emailCommon.GetEmailTemplate("email-verification")
		if err := s.emailSvc.SendTokenEmail(ctx, user.ID.String(), user.Email, emailTemplate.TokenType, emailTemplate.Subject, emailTemplate.Body, emailTemplate.ExpiresIn); err != nil {
			return user, errors.NewHTTPError(500, "Failed to send verification email", err)
		}
	}
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		user.Password = string(hashedPassword)
		if err != nil {
			return nil, errors.NewHTTPError(http.StatusInternalServerError, "Password hashing failed", err)
		}
	}

	user.UpdatedAt = utils.NowUTC()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, errors.NewHTTPError(http.StatusInternalServerError, "Failed to update user", err)
	}

	return user, nil
}

// GenerateSessionToken creates a new JWT token for user authentication.
// It generates a token with the specified expiration time for secure session management.
func (s *Service) GenerateSessionToken(ctx context.Context, userID string, expiresIn time.Duration) (string, error) {
	// Delete all previous session tokens for this user before generating a new one
	_ = s.tokenSvc.DeleteAllOfType(ctx, userID, "session")
	return s.tokenSvc.GenerateToken(ctx, userID, "session", expiresIn)
}

// DeleteSessionToken invalidates a user's session token.
// It removes the token from the valid tokens list to prevent further use.
func (s *Service) DeleteSessionToken(ctx context.Context, token string) error {
	return s.tokenSvc.DeleteToken(ctx, token)
}

// DeleteAccount permanently removes a user account and all associated data.
// This operation is irreversible and should be used with caution.
func (s *Service) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "Failed to find user", err)
	}
	if user == nil {
		return errors.NewHTTPError(http.StatusNotFound, "User not found", nil)
	}

	// Send account deletion confirmation email before deleting
	if err := s.emailSvc.SendAccountDeletedEmail(ctx, user.Email); err != nil {
		// Log the error but don't fail account deletion for email
		// This is a non-critical email
		log.Printf("Account deletion email failed: %v", err)
	}

	// Delete all user tokens
	if err := s.tokenSvc.DeleteAllTokens(ctx, userID.String()); err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "Failed to delete user tokens", err)
	}

	// Delete user account
	if err := s.userRepo.Delete(ctx, user); err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "Failed to delete user account", err)
	}

	return nil
}

// Note: Rate limiting is handled in middleware.
