package dto

import (
	"github.com/KeplorStudios/keplor-core/internal/common/errors"
)

// Response is a generic API response structure for HTTP handlers.
type Response struct {
	Success bool             `json:"success"`           // Indicates if the request was successful
	Message string           `json:"message,omitempty"` // Optional message for the response
	Data    interface{}      `json:"data,omitempty"`    // Optional data payload
	Error   *errors.APIError `json:"error,omitempty"`   // Optional error details
}
