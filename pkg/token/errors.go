// Package token re-exports application errors for consumers of the token service.
package token

import "github.com/KeplorStudios/keplor-core/internal/common/apperr"

var (
	ErrConflict     = apperr.ErrConflict
	ErrUnauthorized = apperr.ErrUnauthorized
	ErrNotFound     = apperr.ErrNotFound
)
