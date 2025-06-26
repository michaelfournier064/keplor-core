// Package platform contains shared helpers used across packages.
package platform

// ValidationError is returned when a request fails validation. The Field and
// Message describe the offending input.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// BusinessError represents a domain specific error that is not necessarily a
// programming failure.
type BusinessError struct {
	Reason string
}

func (e *BusinessError) Error() string {
	return e.Reason
}

// SanitizeError converts an error to a user friendly string.
func SanitizeError(err error) string {
	switch e := err.(type) {
	case *ValidationError:
		return e.Message
	case *BusinessError:
		return e.Reason
	default:
		return "An unexpected error occurred."
	}
}
