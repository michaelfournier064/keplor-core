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
	"time"
)

// NowUTC returns the current UTC time truncated to the nearest second.
// This ensures consistent time precision across the application and avoids microsecond/nanosecond precision issues.
//
// Returns:
//   - time.Time: Current UTC time truncated to seconds
//
// Example:
//
//	currentTime := utils.NowUTC()
//	// Use for database timestamps and consistent time handling
func NowUTC() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

// AddDuration adds a duration to the current UTC time.
// This provides a consistent way to calculate future timestamps.
//
// Parameters:
//   - duration: The duration to add
//
// Returns:
//   - time.Time: Current UTC time plus the specified duration
//
// Example:
//
//	futureTime := utils.AddDuration(24 * time.Hour)
//	// Returns: Current time + 24 hours
func AddDuration(duration time.Duration) time.Time {
	return NowUTC().Add(duration)
}

// IsAfterNow checks if a given time is after the current UTC time.
// This provides a consistent way to check if a timestamp is in the future.
//
// Parameters:
//   - t: The time to check
//
// Returns:
//   - bool: True if the time is after now, false otherwise
//
// Example:
//
//	if utils.IsAfterNow(expiryTime) {
//	    // Time is in the future
//	}
func IsAfterNow(t time.Time) bool {
	return t.After(NowUTC())
}
