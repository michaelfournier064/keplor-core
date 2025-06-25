package platform

// ...existing code...

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

type BusinessError struct {
	Reason string
}

func (e *BusinessError) Error() string {
	return e.Reason
}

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

// ...existing code...
