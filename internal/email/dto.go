// Package email provides email functionality for the Keplor Core API.
// It includes email sending, template management, and email validation features
// with support for both plain text and HTML email formats.
//
// The package is organized into the following components:
//   - DTOs: Request and response data structures for email operations
//   - Handlers: HTTP request handlers for email endpoints
//   - Service: Business logic implementation for email sending
//   - Repository: Data access layer for email persistence
//   - Utilities: Email-specific validation and template functions
//
// Example usage:
//
//	emailService := email.NewService(emailRepo, smtpConfig)
//	response, err := emailService.SendEmail(ctx, &email.SendEmailRequest{
//	    To:      "user@example.com",
//	    Subject: "Welcome",
//	    Body:    "Welcome to our platform!",
//	})
//
// Dependencies:
//   - common/errors: Error types and validation error handling
//   - common/utils: Utility functions for validation and time operations
package email

import (
	"time"

	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/utils"
)

// SendEmailRequest represents a request to send a plain email.
// It contains the recipient, subject, and body content for email delivery.
// All fields are required and must pass validation before processing.
//
// Fields:
//   - To: Recipient email address (must be valid email format)
//   - Subject: Email subject line (must not be empty, maximum 200 characters)
//   - Body: Email body content (must not be empty, maximum 10000 characters)
//
// Example:
//
//	req := &SendEmailRequest{
//	    To:      "user@example.com",
//	    Subject: "Welcome to our platform",
//	    Body:    "Thank you for registering with our service.",
//	}
//
// Constraints:
//   - To must be a valid email format
//   - Subject must not be empty and within length limits
//   - Body must not be empty and within length limits
type SendEmailRequest struct {
	To      string `json:"to" validate:"required"`
	Subject string `json:"subject" validate:"required"`
	Body    string `json:"body" validate:"required"`
}

// Validate validates the SendEmailRequest fields using centralized validation helpers.
// It checks email format, subject requirements, and body content to ensure
// all fields meet the application's validation standards.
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
//   - ValidationError: If To email is empty or invalid format
//   - ValidationError: If Subject is empty or exceeds length limits
//   - ValidationError: If Body is empty or exceeds length limits
func (r *SendEmailRequest) Validate() error {
	if err := utils.ValidateEmailField("To", r.To); err != nil {
		return err
	}
	if err := utils.ValidateRequiredField("Subject", r.Subject); err != nil {
		return err
	}
	if !utils.IsValidSubject(r.Subject) {
		return &errors.ValidationError{
			Field:   "Subject",
			Message: "Subject must not be empty and cannot exceed 200 characters",
		}
	}
	if err := utils.ValidateRequiredField("Body", r.Body); err != nil {
		return err
	}
	if !utils.IsValidBody(r.Body) {
		return &errors.ValidationError{
			Field:   "Body",
			Message: "Body must not be empty and cannot exceed 10000 characters",
		}
	}
	return nil
}

// SendEmailResponse represents the response for successful email sending.
// It provides confirmation of email delivery with metadata.
//
// Fields:
//   - Message: Success message confirming email delivery
//   - EmailID: Unique identifier for the sent email (if available)
//   - SentAt: Timestamp when the email was sent
//
// Example:
//
//	response := &SendEmailResponse{
//	    Message: "Email sent successfully",
//	    EmailID: "email_123456",
//	    SentAt:  time.Now(),
//	}
type SendEmailResponse struct {
	Message string    `json:"message"`
	EmailID string    `json:"email_id,omitempty"`
	SentAt  time.Time `json:"sent_at"`
}

// EmailErrorResponse represents an error response for email operations.
// It provides a consistent error response structure for email failures.
//
// Fields:
//   - Message: Error message describing the failure
//   - Code: Machine-readable error code for email failures
//
// Example:
//
//	response := &EmailErrorResponse{
//	    Message: "Failed to send email",
//	    Code:    "EMAIL_SEND_FAILED",
//	}
type EmailErrorResponse struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}
