// Package utils provides general utility functions for the Keplor Core API.
// It includes validation utilities, time operations, and constants used across
// multiple packages for consistent data validation and processing.
//
// The package is organized into the following components:
//   - Validation utilities: Email, password, username, and field validation functions
//   - Time utilities: UTC time operations and duration calculations
//   - Constants: Application-wide constants for validation and configuration
//
// Example usage:
//
//	if err := utils.ValidateEmailField("Email", user.Email); err != nil {
//	    // Handle validation error
//	}
//	currentTime := utils.NowUTC()
//
// Dependencies:
//   - common/errors: Error types and validation error handling
//   - regexp: Regular expression support for validation patterns
package utils

// Constants for validation and configuration

const (
	// Token-related constants
	MinTokenLength = 16 // Minimum length for secure tokens
	MaxTokenLength = 64 // Maximum length for token storage

	// Password-related constants
	MinPasswordLength = 8  // Minimum password length for security
	MaxPasswordLength = 64 // Maximum password length for storage

	// Username-related constants
	MinUsernameLength = 3  // Minimum username length for usability
	MaxUsernameLength = 20 // Maximum username length for display

	// Email-related constants
	MaxEmailLength = 254 // Maximum email length per RFC 5321

	// Email content constants
	MaxSubjectLength = 200   // Maximum length for email subject lines
	MaxBodyLength    = 10000 // Maximum length for email body content
)
