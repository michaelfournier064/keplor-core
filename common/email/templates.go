// Package email provides email template management for the Keplor Core API.
// It includes predefined email templates, template retrieval utilities, and centralized email content management.
//
// The package is organized into the following components:
//   - Email templates: Predefined templates for common email scenarios
//   - Template management: Template retrieval and validation utilities
//   - Content centralization: Eliminates hardcoded email content throughout the app
//
// Example usage:
//
//	template, exists := email.GetEmailTemplate("email_verification")
//	if exists {
//	    body := fmt.Sprintf(template.Body, verificationURL)
//	    // Send email with template content
//	}
//
// Dependencies:
//   - time: Duration handling for template expiration times
package email

import (
	"time"
)

// EmailTemplate represents a reusable email template with metadata.
// It contains the subject, body content, expiration duration, and token type
// for email templates that require token-based actions.
//
// Fields:
//   - Subject: Email subject line
//   - Body: Email body content (supports printf-style formatting)
//   - ExpiresIn: Duration until the associated token expires (optional)
//   - TokenType: Type of token associated with this template (optional)
//
// Example:
//
//	template := EmailTemplate{
//	    Subject:   "Welcome to our platform",
//	    Body:      "Hello %s, welcome to our service!",
//	    ExpiresIn: 24 * time.Hour,
//	    TokenType: "email_verification",
//	}
type EmailTemplate struct {
	Subject   string        // Email subject line
	Body      string        // Email body content with optional formatting
	ExpiresIn time.Duration // Token expiration duration (optional)
	TokenType string        // Associated token type (optional)
}

// EmailTemplates contains all predefined email templates used across the application.
// This centralizes email content and eliminates hardcoded templates throughout the codebase.
// Each template is identified by a unique name and contains all necessary metadata.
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
// It provides a safe way to access predefined email templates with existence checking.
//
// Parameters:
//   - name: The name of the template to retrieve
//
// Returns:
//   - EmailTemplate: The requested template if found
//   - bool: True if the template exists, false otherwise
//
// Example:
//
//	template, exists := email.GetEmailTemplate("email_verification")
//	if !exists {
//	    // Handle missing template
//	}
//	body := fmt.Sprintf(template.Body, verificationURL)
func GetEmailTemplate(name string) (EmailTemplate, bool) {
	template, exists := EmailTemplates[name]
	return template, exists
}
