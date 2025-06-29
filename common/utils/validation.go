// Package utils provides general utility functions for the Keplor Core API.
// It includes validation utilities, time operations, and constants used across multiple packages.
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

import (
	"regexp"

	"github.com/KeplorStudios/keplor-core/common/errors"
)

// IsValidEmail validates that the provided string is a valid email address.
// The function checks for proper email format, length constraints, and common email address patterns.
//
// Parameters:
//   - email: The email address string to validate
//
// Returns:
//   - bool: True if the email is valid, false otherwise
//
// Example:
//
//	if utils.IsValidEmail("user@example.com") {
//	    // Process valid email
//	}
//
// Error conditions:
//   - None: Function always returns a boolean value
func IsValidEmail(email string) bool {
	re := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	return re.MatchString(email) && len(email) <= MaxEmailLength
}

// IsValidPassword validates that the provided string meets password requirements.
// The function checks for minimum length and ensures the password contains at least one character.
//
// Parameters:
//   - password: The password string to validate
//
// Returns:
//   - bool: True if the password meets requirements, false otherwise
//
// Example:
//
//	if utils.IsValidPassword("securepassword123") {
//	    // Process valid password
//	}
//
// Error conditions:
//   - None: Function always returns a boolean value
func IsValidPassword(password string) bool {
	return len(password) >= MinPasswordLength && len(password) <= MaxPasswordLength
}

// IsValidUsername validates that the provided string meets username requirements.
// The function checks for length constraints and ensures the username contains only allowed characters.
//
// Parameters:
//   - username: The username string to validate
//
// Returns:
//   - bool: True if the username meets requirements, false otherwise
//
// Example:
//
//	if utils.IsValidUsername("user123") {
//	    // Process valid username
//	}
//
// Error conditions:
//   - None: Function always returns a boolean value
func IsValidUsername(username string) bool {
	if len(username) < MinUsernameLength || len(username) > MaxUsernameLength {
		return false
	}

	// Check for whitespace characters
	re := regexp.MustCompile(`\s`)
	if re.MatchString(username) {
		return false
	}

	// Allow letters, numbers, and specific special characters
	re = regexp.MustCompile(`^[a-zA-Z0-9.!@#$%^&*\-+=]+$`)
	return re.MatchString(username)
}

// IsValidSubject validates that the provided string meets email subject requirements.
// The function checks for length constraints and ensures the subject is not empty.
//
// Parameters:
//   - subject: The subject string to validate
//
// Returns:
//   - bool: True if the subject meets requirements, false otherwise
//
// Example:
//
//	if utils.IsValidSubject("Welcome to our platform") {
//	    // Process valid subject
//	}
//
// Error conditions:
//   - None: Function always returns a boolean value
func IsValidSubject(subject string) bool {
	return len(subject) > 0 && len(subject) <= MaxSubjectLength
}

// IsValidBody validates that the provided string meets email body requirements.
// The function checks for length constraints and ensures the body is not empty.
//
// Parameters:
//   - body: The body string to validate
//
// Returns:
//   - bool: True if the body meets requirements, false otherwise
//
// Example:
//
//	if utils.IsValidBody("Thank you for registering with our service.") {
//	    // Process valid body
//	}
//
// Error conditions:
//   - None: Function always returns a boolean value
func IsValidBody(body string) bool {
	return len(body) > 0 && len(body) <= MaxBodyLength
}

// ValidateEmailField validates that a field contains a valid email address.
// It provides a convenient wrapper for email validation with proper error formatting.
//
// Parameters:
//   - fieldName: The name of the field being validated
//   - email: The email address to validate
//
// Returns:
//   - error: ValidationError if the email is invalid, nil otherwise
//
// Example:
//
//	if err := utils.ValidateEmailField("Email", user.Email); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If email is empty
//   - ValidationError: If email format is invalid
func ValidateEmailField(fieldName, email string) error {
	if err := ValidateRequiredField(fieldName, email); err != nil {
		return err
	}
	if !IsValidEmail(email) {
		return &errors.ValidationError{
			Field:   fieldName,
			Message: errors.ErrMsgInvalidEmail,
		}
	}
	return nil
}

// ValidatePasswordField validates that a field contains a valid password.
// It provides a convenient wrapper for password validation with proper error formatting.
//
// Parameters:
//   - fieldName: The name of the field being validated
//   - password: The password to validate
//
// Returns:
//   - error: ValidationError if the password is invalid, nil otherwise
//
// Example:
//
//	if err := utils.ValidatePasswordField("Password", req.Password); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If password is empty
//   - ValidationError: If password doesn't meet requirements
func ValidatePasswordField(fieldName, password string) error {
	if err := ValidateRequiredField(fieldName, password); err != nil {
		return err
	}
	if !IsValidPassword(password) {
		return &errors.ValidationError{
			Field:   fieldName,
			Message: errors.ErrMsgInvalidPassword,
		}
	}
	return nil
}

// ValidateUsernameField validates that a field contains a valid username.
// It provides a convenient wrapper for username validation with proper error formatting.
//
// Parameters:
//   - fieldName: The name of the field being validated
//   - username: The username to validate
//
// Returns:
//   - error: ValidationError if the username is invalid, nil otherwise
//
// Example:
//
//	if err := utils.ValidateUsernameField("Username", req.Username); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If username is empty
//   - ValidationError: If username doesn't meet requirements
func ValidateUsernameField(fieldName, username string) error {
	if err := ValidateRequiredField(fieldName, username); err != nil {
		return err
	}
	if !IsValidUsername(username) {
		return &errors.ValidationError{
			Field:   fieldName,
			Message: errors.ErrMsgInvalidUsername,
		}
	}
	return nil
}

// ValidateTokenField validates that a field contains a valid token.
// It provides a convenient wrapper for token validation with proper error formatting.
//
// Parameters:
//   - fieldName: The name of the field being validated
//   - token: The token to validate
//
// Returns:
//   - error: ValidationError if the token is invalid, nil otherwise
//
// Example:
//
//	if err := utils.ValidateTokenField("Token", req.Token); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If token is empty
//   - ValidationError: If token doesn't meet requirements
func ValidateTokenField(fieldName, token string) error {
	if err := ValidateRequiredField(fieldName, token); err != nil {
		return err
	}
	if len(token) < MinTokenLength || len(token) > MaxTokenLength {
		return &errors.ValidationError{
			Field:   fieldName,
			Message: "Token must be between 16 and 64 characters",
		}
	}
	return nil
}

// ValidateThemeField validates that a field contains a valid theme value.
// It provides a convenient wrapper for theme validation with proper error formatting.
//
// Parameters:
//   - fieldName: The name of the field being validated
//   - theme: The theme to validate
//
// Returns:
//   - error: ValidationError if the theme is invalid, nil otherwise
//
// Example:
//
//	if err := utils.ValidateThemeField("Theme", "dark"); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If theme is not one of the allowed values
func ValidateThemeField(fieldName, theme string) error {
	allowedThemes := []string{"light", "dark", "auto"}
	for _, allowed := range allowedThemes {
		if theme == allowed {
			return nil
		}
	}
	return &errors.ValidationError{
		Field:   fieldName,
		Message: "Theme must be one of: light, dark, auto",
	}
}

// ValidateRequiredField validates that a field is not empty.
// It provides a convenient wrapper for required field validation with proper error formatting.
//
// Parameters:
//   - fieldName: The name of the field being validated
//   - value: The value to validate
//
// Returns:
//   - error: ValidationError if the field is empty, nil otherwise
//
// Example:
//
//	if err := utils.ValidateRequiredField("Identifier", req.Identifier); err != nil {
//	    // Handle validation error
//	}
//
// Error conditions:
//   - ValidationError: If field is empty
func ValidateRequiredField(fieldName, value string) error {
	if value == "" {
		return &errors.ValidationError{
			Field:   fieldName,
			Message: fieldName + " is required",
		}
	}
	return nil
}
