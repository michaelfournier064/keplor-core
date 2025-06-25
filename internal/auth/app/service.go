package app

import (
	"context"
	"errors"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/auth/domain"
	"github.com/KeplorStudios/keplor-core/internal/auth/port"
	platform "github.com/KeplorStudios/keplor-core/internal/common"
	"github.com/KeplorStudios/keplor-core/internal/common/apperr"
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
	userRepo    port.UserRepository
	platformSvc *platform.Service
}

// NewService returns a Service.
func NewService(ur port.UserRepository, platformSvc *platform.Service) *Service {
        return &Service{
                userRepo:    ur,
                platformSvc: platformSvc,
        }
}

// Register creates a user.
func (s *Service) Register(ctx context.Context, req *port.RegisterRequest) (*domain.User, error) {
	if err := req.Validate(); err != nil {
		return nil, apperr.New(apperr.CodeBadRequest, "invalid registration request", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperr.New(apperr.CodeInternal, "password hashing failed", err)
	}
	now := platform.NowUTC()
	user := &domain.User{
		Email:     req.Email,
		Username:  req.Username,
		Password:  string(hash),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, apperr.New(apperr.CodeInternal, "user creation failed", err)
	}
        if s.platformSvc != nil {
                template := "Click the link to verify your email: %s\n\nThis link will expire in 24 hours."
                err = s.platformSvc.SendTokenEmail(ctx, user.ID.String(), user.Email, "email_verification", "Email Verification Required", template, 24*time.Hour)
                if err != nil {
                        return user, apperr.New(apperr.CodeInternal, "failed to send verification email", err)
                }
        }
        return user, nil
}

// Authenticate checks credentials.
func (s *Service) Authenticate(ctx context.Context, identifier, password string) (*domain.User, error) {
	if identifier == "" || password == "" {
		return nil, apperr.New(apperr.CodeBadRequest, "identifier and password are required", nil)
	}
	var userModel *domain.User
	var err error
	if platform.IsValidEmail(identifier) {
		userModel, err = s.userRepo.FindByEmail(ctx, identifier)
	} else {
		userModel, err = s.userRepo.FindByUsername(ctx, identifier)
	}
	if err != nil {
		return nil, apperr.New(apperr.CodeInternal, "internal error", err)
	}
	if userModel == nil {
		return nil, apperr.New(apperr.CodeUnauthorized, "invalid credentials", nil)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(userModel.Password), []byte(password)); err != nil {
		return nil, apperr.New(apperr.CodeUnauthorized, "invalid credentials", nil)
	}
	if !userModel.EmailVerified {
		return nil, apperr.New(apperr.CodeUnauthorized, "email not verified", nil)
	}
	return userModel, nil
}

// ForgotPassword sends a password reset email if the user exists.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	userModel, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return apperr.New(apperr.CodeInternal, "failed to find user", err)
	}
	if userModel == nil {
		return nil
	}
        if s.platformSvc == nil {
                return nil
        }
        template := "Click the link to reset your password: %s\n\nThis link will expire in 1 hour."
        return s.platformSvc.SendTokenEmail(ctx, userModel.ID.String(), userModel.Email, "password_reset", "Password Reset Request", template, time.Hour)
}

// VerifyEmail verifies a user's email.
func (s *Service) VerifyEmail(ctx context.Context, req *port.VerifyEmailRequest) (*port.VerifyEmailResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, apperr.New(apperr.CodeBadRequest, "invalid verify email request", err)
	}
        if s.platformSvc == nil {
                return nil, apperr.ErrUnauthorized
        }
        pr, err := s.platformSvc.TokenService.ValidateToken(ctx, req.Token, "email_verification")
        if err != nil {
                return nil, apperr.New(apperr.CodeUnauthorized, "invalid or expired token", err)
        }
	uid, err := uuid.Parse(pr.UserID)
	if err != nil {
		return nil, apperr.New(apperr.CodeBadRequest, "invalid user id", err)
	}
	userModel, err := s.userRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, apperr.New(apperr.CodeInternal, "failed to find user", err)
	}
	if userModel == nil {
		return nil, apperr.ErrNotFound
	}
	userModel.EmailVerified = true
	userModel.UpdatedAt = platform.NowUTC()
	if err := s.userRepo.Update(ctx, userModel); err != nil {
		return nil, apperr.New(apperr.CodeInternal, "failed to update user", err)
	}
        if s.platformSvc != nil {
                template := "Your email has been successfully verified"
                if err := s.platformSvc.SendPlainEmail(ctx, userModel.Email, "Email Verification Successful", template); err != nil {
                        return nil, apperr.New(apperr.CodeInternal, "failed to send verification success email", err)
                }
        }
	return &port.VerifyEmailResponse{
		Email:         userModel.Email,
		EmailVerified: true,
		Message:       "Email successfully verified",
	}, nil
}

// ResetPassword resets a password with a token.
func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
        if s.platformSvc == nil {
                return apperr.ErrUnauthorized
        }
        pr, err := s.platformSvc.TokenService.ValidateToken(ctx, token, "password_reset")
        if err != nil {
                return apperr.New(apperr.CodeUnauthorized, "invalid or expired token", err)
        }
	passwordHash, err := s.HashPassword(password)
	if err != nil {
		return apperr.New(apperr.CodeInternal, "password hashing failed", err)
	}
	uid, err := uuid.Parse(pr.UserID)
	if err != nil {
		return apperr.New(apperr.CodeBadRequest, "invalid user id", err)
	}
	userModel, err := s.userRepo.FindByID(ctx, uid)
	if err != nil {
		return apperr.New(apperr.CodeInternal, "failed to find user", err)
	}
	if userModel == nil {
		return apperr.ErrNotFound
	}
	userModel.Password = string(passwordHash)
	userModel.UpdatedAt = platform.NowUTC()
	if err := s.userRepo.Update(ctx, userModel); err != nil {
		return apperr.New(apperr.CodeInternal, "failed to update user password", err)
	}
        if s.platformSvc != nil {
                template := "Your password has been successfully reset"
                if err := s.platformSvc.SendPlainEmail(ctx, userModel.Email, "Password Reset Successful", template); err != nil {
                        return apperr.New(apperr.CodeInternal, "failed to send password reset success email", err)
                }
                return s.platformSvc.TokenService.DeleteToken(ctx, token)
        }
        return nil
}

// UpdateUser updates a user's information.
func (s *Service) UpdateUser(ctx context.Context, userID uuid.UUID, req *port.UpdateUserRequest) (*domain.User, error) {
	if err := req.Validate(); err != nil {
		return nil, apperr.New(apperr.CodeBadRequest, "invalid update user request", err)
	}
	passwordHash, err := s.HashPassword(req.Password)
	if err != nil {
		return nil, apperr.New(apperr.CodeInternal, "password hashing failed", err)
	}
	userModel, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, apperr.New(apperr.CodeInternal, "failed to find user", err)
	}
	if userModel == nil {
		return nil, apperr.ErrNotFound
	}
	userModel.Email = req.Email
	userModel.Username = req.Username
	userModel.Password = passwordHash
	userModel.UpdatedAt = platform.NowUTC()
	if err := s.userRepo.Update(ctx, userModel); err != nil {
		return nil, apperr.New(apperr.CodeInternal, "failed to update user", err)
	}
	return userModel, nil
}

// GenerateSessionToken creates a session token for the given user.
func (s *Service) GenerateSessionToken(ctx context.Context, userID string, expiresIn time.Duration) (string, error) {
        if s.platformSvc == nil {
                return "", apperr.ErrInternal
        }
        return s.platformSvc.TokenService.GenerateToken(ctx, userID, "session", expiresIn)
}

// DeleteSessionToken removes a session token.
func (s *Service) DeleteSessionToken(ctx context.Context, token string) error {
        if s.platformSvc == nil {
                return nil
        }
        return s.platformSvc.TokenService.DeleteToken(ctx, token)
}

// DeleteAccount deletes a user account and all tokens.
func (s *Service) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
        if s.platformSvc != nil {
                if err := s.platformSvc.TokenService.DeleteAllTokens(ctx, userID.String()); err != nil {
                        return apperr.New(apperr.CodeInternal, "failed to delete user tokens", err)
                }
        }
        userModel := &domain.User{ID: userID}
        if err := s.userRepo.Delete(ctx, userModel); err != nil {
                return apperr.New(apperr.CodeInternal, "failed to delete user", err)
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
