// Package email provides email service functionality for the Keplor Core API.
// It includes email sending, template management, and SMTP integration with
// support for both plain text and token-based email operations.
//
// The package is organized into the following components:
//   - Service: Business logic implementation for email operations
//   - SMTP sender: SMTP-based email delivery implementation
//   - Email interfaces: Generic interfaces for email delivery
//   - Template integration: Email template management and token integration
//
// Example usage:
//
//	emailService := email.NewEmailService(smtpSender, tokenService)
//	err := emailService.SendWelcomeEmail(ctx, "user@example.com", "username")
//	if err != nil {
//	    // Handle email sending error
//	}
//
// Dependencies:
//   - common/errors: Error types and HTTP error handling
//   - internal/token: Token service for secure email operations
//   - net/smtp: SMTP client for email delivery
//   - crypto/tls: TLS configuration for secure SMTP connections
package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/smtp"
	"os"
	"time"

	emailCommon "github.com/KeplorStudios/keplor-core/common/email"
	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/internal/token"
)

// EmailSender defines email sending operations.
// It provides a generic interface for email delivery with different implementations.
type EmailSender interface {
	// SendEmail sends an email to the specified recipient.
	// It handles the actual email delivery mechanism.
	SendEmail(to, subject, body string) error
}

// SMTPSender implements email sending via SMTP.
// It provides SMTP-based email delivery with proper security settings
// and environment-specific configuration.
//
// Fields:
//   - Host: SMTP server hostname
//   - Port: SMTP server port
//   - Username: SMTP authentication username
//   - Password: SMTP authentication password
//   - From: Sender email address
//   - Env: Environment name for security configuration
type SMTPSender struct {
	Host     string // SMTP server hostname
	Port     string // SMTP server port
	Username string // SMTP authentication username
	Password string // SMTP authentication password
	From     string // Sender email address
	Env      string // Environment name for security configuration
}

// NewSMTPSender creates an SMTP sender from environment variables.
// It initializes the SMTP configuration from environment variables
// and returns a ready-to-use SMTP sender with proper security settings.
//
// Returns:
//   - *SMTPSender: Initialized SMTP sender with environment-based configuration
//
// Example:
//
//	sender := email.NewSMTPSender()
//	err := sender.SendEmail("user@example.com", "Subject", "Body")
func NewSMTPSender() *SMTPSender {
	return &SMTPSender{
		Host:     os.Getenv("SMTP_HOST"),
		Port:     os.Getenv("SMTP_PORT"),
		Username: os.Getenv("SMTP_USERNAME"),
		Password: os.Getenv("SMTP_PASSWORD"),
		From:     os.Getenv("SMTP_FROM"),
		Env:      os.Getenv("ENV"),
	}
}

// SendEmail sends an email via SMTP with appropriate security settings.
// It handles SMTP connection, authentication, and email delivery with
// environment-specific security configurations.
//
// Parameters:
//   - to: Recipient email address
//   - subject: Email subject line
//   - body: Email body content
//
// Returns:
//   - error: HTTPError if email sending fails, nil otherwise
//
// Example:
//
//	err := sender.SendEmail("user@example.com", "Welcome", "Welcome to our platform!")
func (s *SMTPSender) SendEmail(to, subject, body string) error {
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", s.From, to, subject, body)
	hostPort := s.Host + ":" + s.Port

	insecure := false
	switch s.Env {
	case "development":
		insecure = true
	case "production":
		insecure = false
	default:
		insecure = false
	}

	tlsconfig := &tls.Config{
		ServerName:         s.Host,
		InsecureSkipVerify: insecure,
	}

	if (s.Env == "production" || s.Env == "prod") && tlsconfig.InsecureSkipVerify {
		return errors.NewHTTPError(http.StatusInternalServerError, "SECURITY: InsecureSkipVerify must not be enabled in production!", nil)
	}

	c, err := smtp.Dial(hostPort)
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp dial error", err)
	}
	defer c.Close()

	if ok, _ := c.Extension("STARTTLS"); ok {
		if err = c.StartTLS(tlsconfig); err != nil {
			return errors.NewHTTPError(http.StatusInternalServerError, "smtp starttls error", err)
		}
	} else {
		if s.Env == "production" || s.Env == "prod" {
			return errors.NewHTTPError(http.StatusInternalServerError, "SMTP server does not support STARTTLS; refusing to send credentials in plain text", nil)
		}
	}
	if s.Env != "development" && s.Env != "dev" && s.Env != "test" {
		if err = c.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return errors.NewHTTPError(http.StatusInternalServerError, "smtp auth error", err)
		}
	}
	if err = c.Mail(s.From); err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp mail error", err)
	}
	if err = c.Rcpt(to); err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp rcpt error", err)
	}
	w, err := c.Data()
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp data error", err)
	}
	_, err = w.Write([]byte(msg))
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp write error", err)
	}
	return w.Close()
}

// EmailServiceInterface defines the interface for email operations.
// It provides methods for various types of email sending operations
// including plain emails, token-based emails, and notification emails.
type EmailServiceInterface interface {
	// SendPlainEmail sends a plain text email without token generation.
	SendPlainEmail(ctx context.Context, userEmail, subject, template string) error

	// SendTokenEmail sends an email with a generated token link.
	SendTokenEmail(ctx context.Context, userID, userEmail, tokenType, subject, template string, expiresIn time.Duration) error

	// SendWelcomeEmail sends a welcome email to new users.
	SendWelcomeEmail(ctx context.Context, userEmail, username string) error

	// SendEmailVerificationSuccessEmail sends a confirmation email when email verification is successful.
	SendEmailVerificationSuccessEmail(ctx context.Context, userEmail string) error

	// SendPasswordResetSuccessEmail sends a confirmation email when password reset is successful.
	SendPasswordResetSuccessEmail(ctx context.Context, userEmail string) error

	// SendAccountDeletedEmail sends a confirmation email when account deletion is successful.
	SendAccountDeletedEmail(ctx context.Context, userEmail string) error
}

// EmailService provides email operations with token integration.
// It coordinates between email sending and token generation for secure
// email-based operations like verification and password reset.
type EmailService struct {
	sender     EmailSender        // SMTP sender implementation used by worker
	tokenSvc   token.TokenService // Token service for secure operations
	outboxRepo OutboxRepository   // Persistent queue for asynchronous e-mail delivery
}

// NewEmailService constructs an EmailService that places outgoing e-mails into
// the transactional outbox table. The actual SMTP delivery is expected to be
// performed by a separate background worker that uses the same EmailService
// with a live SMTP sender.
func NewEmailService(sender EmailSender, tokenSvc token.TokenService, outboxRepo OutboxRepository) *EmailService {
	return &EmailService{
		sender:     sender,
		tokenSvc:   tokenSvc,
		outboxRepo: outboxRepo,
	}
}

// SendPlainEmail sends an email without token generation.
// It sends a plain text email using the provided template content.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - userEmail: Recipient email address
//   - subject: Email subject line
//   - template: Email body template content
//
// Returns:
//   - error: HTTPError if email sending fails, nil otherwise
//
// Example:
//
//	err := emailService.SendPlainEmail(ctx, "user@example.com", "Welcome", "Welcome message")
func (s *EmailService) SendPlainEmail(ctx context.Context, userEmail, subject, template string) error {
	body := fmt.Sprint(template)
	return s.outboxRepo.Enqueue(ctx, &OutboxEmail{
		ToAddress: userEmail,
		Subject:   subject,
		Body:      body,
		Status:    "pending",
		NextTryAt: time.Now(),
	})
}

// SendTokenEmail sends an email with a generated token link.
// It generates a secure token and creates a clickable link for
// email verification, password reset, or other token-based operations.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - userID: User identifier for token generation
//   - userEmail: Recipient email address
//   - tokenType: Type of token to generate
//   - subject: Email subject line
//   - template: Email body template with %s placeholder for the token URL
//   - expiresIn: Token expiration duration
//
// Returns:
//   - error: HTTPError if email sending or token generation fails, nil otherwise
//
// Example:
//
//	err := emailService.SendTokenEmail(ctx, "user123", "user@example.com", "email_verification", "Verify Email", "Click here: %s", 24*time.Hour)
func (s *EmailService) SendTokenEmail(ctx context.Context, userID, userEmail, tokenType, subject, template string, expiresIn time.Duration) error {
	token, err := s.tokenSvc.GenerateToken(ctx, userID, tokenType, expiresIn)
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "send token email: generate token error", err)
	}
	url := fmt.Sprintf("https://%s/%s/%s", os.Getenv("BASE_DOMAIN"), tokenType, token)
	body := fmt.Sprintf(template, url)
	return s.outboxRepo.Enqueue(ctx, &OutboxEmail{
		ToAddress: userEmail,
		Subject:   subject,
		Body:      body,
		Status:    "pending",
		NextTryAt: time.Now(),
	})
}

// SendWelcomeEmail sends a welcome email to new users.
// It personalizes the welcome message with the user's username
// and sends it using the predefined welcome template.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - userEmail: Recipient email address
//   - username: User's username for personalization
//
// Returns:
//   - error: HTTPError if email sending fails, nil otherwise
//
// Example:
//
//	err := emailService.SendWelcomeEmail(ctx, "user@example.com", "john_doe")
func (s *EmailService) SendWelcomeEmail(ctx context.Context, userEmail, username string) error {
	template, exists := emailCommon.GetEmailTemplate("welcome")
	if !exists {
		return errors.NewHTTPError(http.StatusInternalServerError, "welcome email template not found", nil)
	}

	// Personalize the welcome message
	body := fmt.Sprintf("Hello %s,\n\n%s", username, template.Body)
	return s.outboxRepo.Enqueue(ctx, &OutboxEmail{
		ToAddress: userEmail,
		Subject:   template.Subject,
		Body:      body,
		Status:    "pending",
		NextTryAt: time.Now(),
	})
}

// SendEmailVerificationSuccessEmail sends a confirmation email when email verification is successful.
// It uses the predefined email verification success template.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - userEmail: Recipient email address
//
// Returns:
//   - error: HTTPError if email sending fails, nil otherwise
//
// Example:
//
//	err := emailService.SendEmailVerificationSuccessEmail(ctx, "user@example.com")
func (s *EmailService) SendEmailVerificationSuccessEmail(ctx context.Context, userEmail string) error {
	template, exists := emailCommon.GetEmailTemplate("email_verification_success")
	if !exists {
		return errors.NewHTTPError(http.StatusInternalServerError, "email verification success template not found", nil)
	}

	return s.outboxRepo.Enqueue(ctx, &OutboxEmail{
		ToAddress: userEmail,
		Subject:   template.Subject,
		Body:      template.Body,
		Status:    "pending",
		NextTryAt: time.Now(),
	})
}

// SendPasswordResetSuccessEmail sends a confirmation email when password reset is successful.
// It uses the predefined password reset success template.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - userEmail: Recipient email address
//
// Returns:
//   - error: HTTPError if email sending fails, nil otherwise
//
// Example:
//
//	err := emailService.SendPasswordResetSuccessEmail(ctx, "user@example.com")
func (s *EmailService) SendPasswordResetSuccessEmail(ctx context.Context, userEmail string) error {
	template, exists := emailCommon.GetEmailTemplate("password_reset_success")
	if !exists {
		return errors.NewHTTPError(http.StatusInternalServerError, "password reset success template not found", nil)
	}

	return s.outboxRepo.Enqueue(ctx, &OutboxEmail{
		ToAddress: userEmail,
		Subject:   template.Subject,
		Body:      template.Body,
		Status:    "pending",
		NextTryAt: time.Now(),
	})
}

// SendAccountDeletedEmail sends a confirmation email when account deletion is successful.
// It uses the predefined account deletion template.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//   - userEmail: Recipient email address
//
// Returns:
//   - error: HTTPError if email sending fails, nil otherwise
//
// Example:
//
//	err := emailService.SendAccountDeletedEmail(ctx, "user@example.com")
func (s *EmailService) SendAccountDeletedEmail(ctx context.Context, userEmail string) error {
	template, exists := emailCommon.GetEmailTemplate("account_deleted")
	if !exists {
		return errors.NewHTTPError(http.StatusInternalServerError, "account deleted template not found", nil)
	}

	return s.outboxRepo.Enqueue(ctx, &OutboxEmail{
		ToAddress: userEmail,
		Subject:   template.Subject,
		Body:      template.Body,
		Status:    "pending",
		NextTryAt: time.Now(),
	})
}

// Sender returns the underlying EmailSender implementation. Primarily used by
// outbox workers that need direct SMTP access.
func (s *EmailService) Sender() EmailSender {
	return s.sender
}
