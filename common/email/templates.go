package email

import (
	"time"
)

// EmailTemplate represents a reusable email template with metadata.
type EmailTemplate struct {
	Subject   string
	Body      string
	ExpiresIn time.Duration
	TokenType string
}

// EmailTemplates contains all predefined email templates used across the application.
// This centralizes email content and eliminates hardcoded templates.
var EmailTemplates = map[string]EmailTemplate{
	"email_verification": {
		Subject:   "Email Verification Required",
		Body:      "Click the link to verify your email: %s\n\nThis link will expire in 24 hours.",
		ExpiresIn: 24 * time.Hour,
		TokenType: "email_verification",
	},
	"password_reset": {
		Subject:   "Password Reset Request",
		Body:      "Click the link to reset your password: %s\n\nThis link will expire in 1 hour.",
		ExpiresIn: 1 * time.Hour,
		TokenType: "password_reset",
	},
	"email_verification_success": {
		Subject: "Email Verification Successful",
		Body:    "Your email has been successfully verified. You can now log in to your account.",
	},
	"password_reset_success": {
		Subject: "Password Reset Successful",
		Body:    "Your password has been successfully reset. You can now log in with your new password.",
	},
	"welcome": {
		Subject: "Welcome to Keplor",
		Body:    "Welcome to Keplor! Thank you for joining our platform. We're excited to have you on board.",
	},
	"account_deleted": {
		Subject: "Account Deletion Confirmation",
		Body:    "Your account has been successfully deleted. We're sorry to see you go.",
	},
}

// GetEmailTemplate retrieves an email template by name.
func GetEmailTemplate(name string) (EmailTemplate, bool) {
	template, exists := EmailTemplates[name]
	return template, exists
}
