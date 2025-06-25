package apperr

import "errors"

type Code string

const (
    CodeBadRequest   Code = "BadRequest"
    CodeUnauthorized Code = "Unauthorized"
    CodeConflict     Code = "Conflict"
    CodeNotFound     Code = "NotFound"
    CodeInternal     Code = "Internal"
)

type Error struct {
    Code    Code
    Message string
    Err     error
}

func (e *Error) Error() string { return e.Message }
func (e *Error) Unwrap() error { return e.Err }

func New(code Code, msg string, err error) *Error {
    return &Error{Code: code, Message: msg, Err: err}
}

var (
    ErrBadRequest   = New(CodeBadRequest, "bad request", nil)
    ErrUnauthorized = New(CodeUnauthorized, "unauthorized", nil)
    ErrConflict     = New(CodeConflict, "conflict", nil)
    ErrNotFound     = New(CodeNotFound, "not found", nil)
    ErrInternal     = New(CodeInternal, "internal", nil)
)

func Is(err error, code Code) bool {
    var ae *Error
    return errors.As(err, &ae) && ae.Code == code
}
