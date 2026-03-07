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

// registerRoutes mounts all API routes onto the given router.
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
