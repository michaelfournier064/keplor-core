package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/auth/domain"
	"github.com/KeplorStudios/keplor-core/internal/auth/port"
	commonerrors "github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/KeplorStudios/keplor-core/internal/common/service"
	"github.com/KeplorStudios/keplor-core/internal/common/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrEmptyPassword indicates that a provided password was empty.
	ErrEmptyPassword = errors.New("password cannot be empty")
	// ErrMissingCredentials is returned when required credentials are not supplied.
	ErrMissingCredentials = errors.New("missing credentials")
	// ErrUserNotFound is returned when a requested user record does not exist.
	ErrUserNotFound = errors.New("user not found")
	// ErrPasswordMismatch is returned when a password comparison fails.
	ErrPasswordMismatch = errors.New("password mismatch")
	// ErrEmailNotVerified is returned when an email has not been verified yet.
	ErrEmailNotVerified = errors.New("email not verified")
)

// Service handles auth logic.
type Service struct {
	userRepo  port.UserRepository
	commonSvc *service.Service
}

// NewService returns a Service.
func NewService(ur port.UserRepository, commonSvc *service.Service) *Service {
	return &Service{
		userRepo:  ur,
		commonSvc: commonSvc,
	}
}

// Register creates a user.
func (s *Service) Register(ctx context.Context, req *port.RegisterRequest) (*domain.User, error) {
	if err := req.Validate(); err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusBadRequest, "Invalid registration request", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusInternalServerError, "Password hashing failed", err)
	}
	now := utils.NowUTC()
	user := &domain.User{
		Email:     req.Email,
		Username:  req.Username,
		Password:  string(hash),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusInternalServerError, "User creation failed", err)
	}
	template := "Click the link to verify your email: %s\n\nThis link will expire in 24 hours."
	err = s.commonSvc.SendTokenEmail(ctx, user.ID.String(), user.Email, "email_verification", "Email Verification Required", template, 24*time.Hour)
	if err != nil {
		return user, commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to send verification email", err)
	}
	return user, nil
}

// Authenticate checks credentials.
func (s *Service) Authenticate(ctx context.Context, identifier, password string) (*domain.User, error) {
	if identifier == "" || password == "" {
		return nil, commonerrors.NewHTTPError(http.StatusBadRequest, "Identifier and password are required", nil)
	}
	var userModel *domain.User
	var err error
	if utils.IsValidEmail(identifier) {
		userModel, err = s.userRepo.FindByEmail(ctx, identifier)
	} else {
		userModel, err = s.userRepo.FindByUsername(ctx, identifier)
	}
	if err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusInternalServerError, "Internal error", err)
	}
	if userModel == nil {
		return nil, commonerrors.NewHTTPError(http.StatusUnauthorized, "Invalid credentials", nil)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(userModel.Password), []byte(password)); err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusUnauthorized, "Invalid credentials", nil)
	}
	if !userModel.EmailVerified {
		return nil, commonerrors.NewHTTPError(http.StatusUnauthorized, "Email not verified", nil)
	}
	return userModel, nil
}

// ForgotPassword sends a password reset email if the user exists.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	userModel, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to find user", err)
	}
	if userModel == nil {
		return nil
	}
	template := "Click the link to reset your password: %s\n\nThis link will expire in 1 hour."
	return s.commonSvc.SendTokenEmail(ctx, userModel.ID.String(), userModel.Email, "password_reset", "Password Reset Request", template, time.Hour)
}

// VerifyEmail verifies a user's email.
func (s *Service) VerifyEmail(ctx context.Context, req *port.VerifyEmailRequest) (*port.VerifyEmailResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusBadRequest, "Invalid verify email request", err)
	}
	pr, err := s.commonSvc.TokenService.ValidateToken(ctx, req.Token, "email_verification")
	if err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusUnauthorized, "Invalid or expired token", err)
	}
	uid, err := uuid.Parse(pr.UserID)
	if err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusBadRequest, "invalid user id", err)
	}
	userModel, err := s.userRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to find user", err)
	}
	if userModel == nil {
		return nil, commonerrors.NewHTTPError(http.StatusNotFound, "User not found", nil)
	}
	userModel.EmailVerified = true
	userModel.UpdatedAt = utils.NowUTC()
	if err := s.userRepo.Update(ctx, userModel); err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to update user", err)
	}
	template := "Your email has been successfully verified"
	if err := s.commonSvc.SendPlainEmail(ctx, userModel.Email, "Email Verification Successful", template); err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to send verification success email", err)
	}
	return &port.VerifyEmailResponse{
		Email:         userModel.Email,
		EmailVerified: true,
		Message:       "Email successfully verified",
	}, nil
}

// ResetPassword resets a password with a token.
func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	pr, err := s.commonSvc.TokenService.ValidateToken(ctx, token, "password_reset")
	if err != nil {
		return commonerrors.NewHTTPError(http.StatusUnauthorized, "Invalid or expired token", err)
	}
	passwordHash, err := s.HashPassword(password)
	if err != nil {
		return commonerrors.NewHTTPError(http.StatusInternalServerError, "Password hashing failed", err)
	}
	uid, err := uuid.Parse(pr.UserID)
	if err != nil {
		return commonerrors.NewHTTPError(http.StatusBadRequest, "invalid user id", err)
	}
	userModel, err := s.userRepo.FindByID(ctx, uid)
	if err != nil {
		return commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to find user", err)
	}
	if userModel == nil {
		return commonerrors.NewHTTPError(http.StatusNotFound, "User not found", nil)
	}
	userModel.Password = string(passwordHash)
	userModel.UpdatedAt = utils.NowUTC()
	if err := s.userRepo.Update(ctx, userModel); err != nil {
		return commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to update user password", err)
	}
	template := "Your password has been successfully reset"
	if err := s.commonSvc.SendPlainEmail(ctx, userModel.Email, "Password Reset Successful", template); err != nil {
		return commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to send password reset success email", err)
	}
	return s.commonSvc.TokenService.DeleteToken(ctx, token)
}

// UpdateUser updates a user's information.
func (s *Service) UpdateUser(ctx context.Context, userID uuid.UUID, req *port.UpdateUserRequest) (*domain.User, error) {
	if err := req.Validate(); err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusBadRequest, "Invalid update user request", err)
	}
	passwordHash, err := s.HashPassword(req.Password)
	if err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusInternalServerError, "Password hashing failed", err)
	}
	userModel, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to find user", err)
	}
	if userModel == nil {
		return nil, commonerrors.NewHTTPError(http.StatusNotFound, "User not found", nil)
	}
	userModel.Email = req.Email
	userModel.Username = req.Username
	userModel.Password = passwordHash
	userModel.UpdatedAt = utils.NowUTC()
	if err := s.userRepo.Update(ctx, userModel); err != nil {
		return nil, commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to update user", err)
	}
	return userModel, nil
}

// GenerateSessionToken creates a session token for the given user.
func (s *Service) GenerateSessionToken(ctx context.Context, userID string, expiresIn time.Duration) (string, error) {
	return s.commonSvc.TokenService.GenerateToken(ctx, userID, "session", expiresIn)
}

// DeleteSessionToken removes a session token.
func (s *Service) DeleteSessionToken(ctx context.Context, token string) error {
	return s.commonSvc.TokenService.DeleteToken(ctx, token)
}

// DeleteAccount deletes a user account and all tokens.
func (s *Service) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	if err := s.commonSvc.TokenService.DeleteAllTokens(ctx, userID.String()); err != nil {
		return commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to delete user tokens", err)
	}
	userModel := &domain.User{ID: userID}
	if err := s.userRepo.Delete(ctx, userModel); err != nil {
		return commonerrors.NewHTTPError(http.StatusInternalServerError, "Failed to delete user", err)
	}
	return nil
}

// HashPassword hashes a password.
func (s *Service) HashPassword(password string) (string, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// Note: Rate limiting is handled in middleware.
