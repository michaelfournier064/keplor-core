// Package utils provides general utility functions for the application.
// This file contains constants used across multiple packages.
package utils

// Constants for validation and configuration

const (
	// Token-related constants
	MinTokenLength = 16
	MaxTokenLength = 64

	// Password-related constants
	MinPasswordLength = 8
	MaxPasswordLength = 64

	// Username-related constants
	MinUsernameLength = 3
	MaxUsernameLength = 20

	// Email-related constants
	MaxEmailLength = 254

	// Email content constants
	MaxSubjectLength = 200   // Maximum length for email subject lines
	MaxBodyLength    = 10000 // Maximum length for email body content
)
