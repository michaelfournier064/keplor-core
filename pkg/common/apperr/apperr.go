// Package apperr defines structured errors used throughout the project. Each
// error has an associated Code that can be checked with the Is helper.
package apperr

import "errors"

// Code represents a categorical error code used by Error.
type Code string

const (
	// CodeBadRequest indicates a validation or usage error.
	CodeBadRequest Code = "BadRequest"
	// CodeUnauthorized indicates the caller is not authenticated.
	CodeUnauthorized Code = "Unauthorized"
	// CodeConflict indicates a data conflict such as a duplicate record.
	CodeConflict Code = "Conflict"
	// CodeNotFound indicates the requested entity does not exist.
	CodeNotFound Code = "NotFound"
	// CodeInternal represents an unexpected server failure.
	CodeInternal Code = "Internal"
)

// Error provides additional context around an error including a Code and
// an optional wrapped error.
type Error struct {
	Code    Code   // machine readable error code
	Message string // human readable message
	Err     error  // underlying error, if any
}

func (e *Error) Error() string { return e.Message }
func (e *Error) Unwrap() error { return e.Err }

// New constructs an Error with the provided code, message and wrapped error.
func New(code Code, msg string, err error) *Error {
	return &Error{Code: code, Message: msg, Err: err}
}

var (
	// ErrBadRequest is returned for malformed input.
	ErrBadRequest = New(CodeBadRequest, "bad request", nil)
	// ErrUnauthorized is returned when authentication fails.
	ErrUnauthorized = New(CodeUnauthorized, "unauthorized", nil)
	// ErrConflict indicates a state conflict such as duplicate data.
	ErrConflict = New(CodeConflict, "conflict", nil)
	// ErrNotFound reports that a resource does not exist.
	ErrNotFound = New(CodeNotFound, "not found", nil)
	// ErrInternal represents an internal server failure.
	ErrInternal = New(CodeInternal, "internal", nil)
)

// Is reports whether err is an Error with the provided Code.
func Is(err error, code Code) bool {
	var ae *Error
	return errors.As(err, &ae) && ae.Code == code
}
