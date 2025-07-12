package token

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/common/logger"
	cmw "github.com/KeplorStudios/keplor-core/common/middleware"
)

// NewAuthMiddleware returns a Chi-compatible middleware that validates opaque
// session tokens (plain tokens, not JWT) using the supplied TokenService. A
// valid header must look like:
//
//	Authorization: Bearer <plain_token>
//
// If validation succeeds, the associated user ID is placed in the request
// context using the key returned by cmw.MiddlewareContextKey(), allowing
// downstream handlers to fetch it via:
//
//	userID, _ := r.Context().Value(cmw.MiddlewareContextKey()).(string)
//
// Multiple active sessions per user are supported because each successful
// login issues a unique token row in the database.
func NewAuthMiddleware(tokenSvc TokenService, log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				api.WriteAuthenticationError(w, "authorization header required", "MISSING_AUTH_HEADER")
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				api.WriteAuthenticationError(w, "authorization header must be Bearer token", "INVALID_AUTH_HEADER")
				return
			}

			plainToken := strings.TrimSpace(parts[1])
			if plainToken == "" {
				api.WriteAuthenticationError(w, "token cannot be empty", "INVALID_TOKEN")
				return
			}

			tokenRow, err := tokenSvc.ValidateToken(r.Context(), plainToken, "session")
			if err != nil {
				log.LogError("token validation failed", err, "token_type", "session")
				api.WriteAuthenticationError(w, "invalid or expired token", "INVALID_TOKEN")
				return
			}

			// Inject user id into context and add a sane timeout.
			ctx := context.WithValue(r.Context(), cmw.MiddlewareContextKey(), tokenRow.UserID)
			ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
