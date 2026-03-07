package main

import (
	"net/http"
	"time"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/internal/auth"
	"github.com/KeplorStudios/keplor-core/internal/health"
	"github.com/KeplorStudios/keplor-core/internal/token"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
)

// registerRoutes mounts all API routes onto the given router under the /api/v1 prefix.
// It applies a global IP-based rate limiter and delegates route registration to each
// domain handler, keeping routing logic co-located with the handlers that own it.
//
// Parameters:
//   - router: The root Chi router to mount routes onto
//   - healthHandler: Handler for health check endpoints
//   - authHandler: Handler for authentication and account management endpoints
//   - tokenHandler: Handler for token management endpoints
//   - requestMiddleware: Middleware for request validation (e.g. Content-Type checks)
//   - authMiddleware: Middleware that enforces session token authentication
func registerRoutes(
	router chi.Router,
	healthHandler *health.HTTPHandler,
	authHandler *auth.HTTPHandler,
	tokenHandler *token.HTTPHandler,
	requestMiddleware *api.RequestMiddleware,
	authMiddleware func(http.Handler) http.Handler,
) {
	router.Route("/api/v1", func(router chi.Router) {
		// Global rate limiter – 100 requests per minute per IP
		router.Use(httprate.LimitByIP(100, time.Minute))

		healthHandler.RegisterRoutes(router)
		authHandler.RegisterRoutes(router, requestMiddleware, authMiddleware)
		tokenHandler.RegisterRoutes(router, requestMiddleware, authMiddleware)
	})
}
