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
type EmailSender interface {
	SendEmail(to, subject, body string) error
}

// SMTPSender implements email sending via SMTP.
type SMTPSender struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
	Env      string
}

// NewSMTPSender creates an SMTP sender from environment variables.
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
type EmailServiceInterface interface {
	SendPlainEmail(ctx context.Context, userEmail, subject, template string) error
	SendTokenEmail(ctx context.Context, userID, userEmail, tokenType, subject, template string, expiresIn time.Duration) error
	SendWelcomeEmail(ctx context.Context, userEmail, username string) error
	SendEmailVerificationSuccessEmail(ctx context.Context, userEmail string) error
	SendPasswordResetSuccessEmail(ctx context.Context, userEmail string) error
	SendAccountDeletedEmail(ctx context.Context, userEmail string) error
}

// EmailService provides email operations with token integration.
type EmailService struct {
	sender   EmailSender
	tokenSvc token.TokenService
}

// NewEmailService creates a new email service with sender and token service.
func NewEmailService(sender EmailSender, tokenSvc token.TokenService) *EmailService {
	return &EmailService{
		sender:   sender,
		tokenSvc: tokenSvc,
	}
}

// SendPlainEmail sends an email without token generation.
func (s *EmailService) SendPlainEmail(ctx context.Context, userEmail, subject, template string) error {
	body := fmt.Sprint(template)
	return s.sender.SendEmail(userEmail, subject, body)
}

// SendTokenEmail sends an email with a generated token link.
func (s *EmailService) SendTokenEmail(ctx context.Context, userID, userEmail, tokenType, subject, template string, expiresIn time.Duration) error {
	token, err := s.tokenSvc.GenerateToken(ctx, userID, tokenType, expiresIn)
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "send token email: generate token error", err)
	}
	url := fmt.Sprintf("https://%s/%s/%s", os.Getenv("BASE_DOMAIN"), tokenType, token)
	body := fmt.Sprintf(template, url)
	return s.sender.SendEmail(userEmail, subject, body)
}

// SendWelcomeEmail sends a welcome email to new users.
func (s *EmailService) SendWelcomeEmail(ctx context.Context, userEmail, username string) error {
	template, exists := emailCommon.GetEmailTemplate("welcome")
	if !exists {
		return errors.NewHTTPError(http.StatusInternalServerError, "welcome email template not found", nil)
	}

	// Personalize the welcome message
	body := fmt.Sprintf("Hello %s,\n\n%s", username, template.Body)
	return s.sender.SendEmail(userEmail, template.Subject, body)
}

// SendEmailVerificationSuccessEmail sends a confirmation email when email verification is successful.
func (s *EmailService) SendEmailVerificationSuccessEmail(ctx context.Context, userEmail string) error {
	template, exists := emailCommon.GetEmailTemplate("email_verification_success")
	if !exists {
		return errors.NewHTTPError(http.StatusInternalServerError, "email verification success template not found", nil)
	}

	return s.sender.SendEmail(userEmail, template.Subject, template.Body)
}

// SendPasswordResetSuccessEmail sends a confirmation email when password reset is successful.
func (s *EmailService) SendPasswordResetSuccessEmail(ctx context.Context, userEmail string) error {
	template, exists := emailCommon.GetEmailTemplate("password_reset_success")
	if !exists {
		return errors.NewHTTPError(http.StatusInternalServerError, "password reset success template not found", nil)
	}

	return s.sender.SendEmail(userEmail, template.Subject, template.Body)
}

// SendAccountDeletedEmail sends a confirmation email when account deletion is successful.
func (s *EmailService) SendAccountDeletedEmail(ctx context.Context, userEmail string) error {
	template, exists := emailCommon.GetEmailTemplate("account_deleted")
	if !exists {
		return errors.NewHTTPError(http.StatusInternalServerError, "account deleted template not found", nil)
	}

	return s.sender.SendEmail(userEmail, template.Subject, template.Body)
}
