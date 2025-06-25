// Package auth re-exports common application errors for external consumers.
package auth

import "github.com/KeplorStudios/keplor-core/pkg/common/apperr"

var (
	ErrConflict     = apperr.ErrConflict
	ErrUnauthorized = apperr.ErrUnauthorized
	ErrNotFound     = apperr.ErrNotFound
)
