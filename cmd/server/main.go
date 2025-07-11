// Package main provides the HTTP server entry point for the Keplor Core API.
// It includes server initialization, dependency injection, route configuration,
// and graceful shutdown handling for production-ready API deployment.
//
// The package is organized into the following components:
//   - Server initialization: HTTP server setup and configuration
//   - Dependency injection: Service and repository initialization
//   - Route configuration: API endpoint routing and middleware setup
//   - Graceful shutdown: Signal handling and clean server termination
//
// Example usage:
//
//	go run cmd/server/main.go
//	# Server will start on the configured port with all endpoints available
//
// Dependencies:
//   - github.com/go-chi/chi/v5: HTTP router and middleware
//   - github.com/joho/godotenv: Environment variable loading
//   - All internal packages: auth, email, health, token services
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	keplorMiddleware "github.com/KeplorStudios/keplor-core/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/common/database"
	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/logger"
	"github.com/KeplorStudios/keplor-core/config"
	"github.com/KeplorStudios/keplor-core/internal/auth"
	"github.com/KeplorStudios/keplor-core/internal/email"
	"github.com/KeplorStudios/keplor-core/internal/health"
	"github.com/KeplorStudios/keplor-core/internal/token"

	"github.com/go-chi/httprate"
	"github.com/joho/godotenv"
)

// main is the entry point for the keplor-core HTTP server.
func main() {
	_ = godotenv.Load()

	log := logger.NewDefaultLogger()

	appConfig, err := config.LoadConfig()
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		log.Error("failed to load application configuration", "status", status, "message", msg, "error", err)
		os.Exit(1)
	}

	db, err := database.InitDB()
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		log.Error("failed to initialize database connection", "status", status, "message", msg, "error", err)
		os.Exit(1)
	}

	userRepo := auth.NewUserRepository(db)
	tokenRepo := token.NewTokenRepository(db)

	tokenSvc := token.NewService(tokenRepo)

	outboxRepo := email.NewOutboxRepository(db)
	emailSender := email.NewSMTPSender()
	emailSvc := email.NewEmailService(emailSender, tokenSvc, outboxRepo)
	healthHandler := health.NewHTTPHandler(db, log)

	authSvc := auth.NewAuthService(userRepo, emailSvc, tokenSvc)

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Compress(5))
	// Add CORS middleware for frontend communication
	router.Use(keplorMiddleware.CORS)

	// Initialize request middleware for enhanced request handling
	requestMiddleware := api.NewRequestMiddleware()

	// Authentication middleware that validates session tokens
	authMiddleware := token.NewAuthMiddleware(tokenSvc, log)

	router.Route("/api/v1", func(router chi.Router) {
		// Global rate limiter – 100 requests per minute per IP
		router.Use(httprate.LimitByIP(100, time.Minute))

		router.Get("/health", healthHandler.HealthHandler)
		router.Get("/health/simple", healthHandler.SimpleHealthHandler)
		router.Get("/health/ready", healthHandler.ReadinessHandler)
		router.Get("/health/live", healthHandler.LivenessHandler)

		authHandler := auth.NewHTTPHandler(authSvc, log)
		// Public auth endpoints (no authentication required)
		router.Group(func(router chi.Router) {
			router.Use(requestMiddleware.ValidateContentType)
			router.Post("/auth/register", http.HandlerFunc(authHandler.RegisterHandler))
			router.Post("/auth/login", http.HandlerFunc(authHandler.LoginHandler))
			router.Post("/auth/forgot-password", http.HandlerFunc(authHandler.ForgotPasswordHandler))
			router.Post("/auth/password-reset", http.HandlerFunc(authHandler.ResetPasswordHandler))
		})

		// Protected auth endpoints (require valid session token)
		router.Group(func(router chi.Router) {
			router.Use(requestMiddleware.ValidateContentType)
			router.Use(authMiddleware) // require authentication
			router.Put("/auth/update-user", http.HandlerFunc(authHandler.UpdateUserHandler))
			router.Delete("/auth/delete-account", http.HandlerFunc(authHandler.DeleteAccountHandler))
		})

		router.Group(func(router chi.Router) {
			router.Use(authMiddleware) // require authentication
			router.Post("/auth/logout", http.HandlerFunc(authHandler.LogoutHandler))
		})

		tokenHandler := token.NewHTTPHandler(tokenSvc, log)
		router.Group(func(router chi.Router) {
			router.Use(requestMiddleware.ValidateContentType)
			router.Use(authMiddleware) // require auth for token management

			router.Post("/tokens/generate", http.HandlerFunc(tokenHandler.GenerateTokenHandler))
			router.Delete("/tokens/delete", http.HandlerFunc(tokenHandler.DeleteTokenHandler))
			router.Delete("/tokens/delete-all", http.HandlerFunc(tokenHandler.DeleteAllTokensHandler))
		})

		// Token validation endpoint can remain public (no credentials needed)
		router.Post("/tokens/validate", http.HandlerFunc(tokenHandler.ValidateTokenHandler))
		// token/link based endpoints
		router.Post("/auth/password-reset/{token}", http.HandlerFunc(authHandler.ResetPasswordHandler))
		router.Post("/auth/email-verification/{token}", http.HandlerFunc(authHandler.VerifyEmailHandler))

		emailHandler := email.NewHTTPHandler(emailSvc, log)
		router.Group(func(router chi.Router) {
			// Apply content-type validation middleware for email endpoints
			router.Use(requestMiddleware.ValidateContentType)

			router.Post("/email/send", http.HandlerFunc(emailHandler.SendEmailHandler))
		})
	})

	server := &http.Server{
		Addr:              ":" + appConfig.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Run migrations before the HTTP server starts listening.
	registerModelsForMigration()
	log.Info("📋 Registered models for database migration", "count", database.GetRegisteredModelCount())

	if err := database.RunMigrations(db); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		log.Error("failed to run database migrations", "status", status, "message", msg, "error", err)
		os.Exit(1)
	}
	log.Info("✅ Database migrations completed successfully")

	// Launch background outbox worker using same DB resources
	workerCtx, workerCancel := context.WithCancel(context.Background())
	email.StartOutboxWorker(workerCtx, outboxRepo, emailSender, log)

	go func() {
		log.Info("🚀 Starting keplor-core HTTP server", "port", appConfig.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	sig := <-quit
	log.Info("🔌 Shutting down server due to signal", "signal", sig)

	shutdownTimeout := 5 * time.Second
	if appConfig.ShutdownTimeout > 0 {
		shutdownTimeout = time.Duration(appConfig.ShutdownTimeout) * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}
	// stop worker
	workerCancel()
	log.Info("👋 Server stopped gracefully")
}

// registerModelsForMigration registers all GORM models so AutoMigrate can create
// or update tables every time the server boots.
func registerModelsForMigration() {
	database.RegisterModels(
		&auth.User{},
		&token.Token{},
		&email.OutboxEmail{},
	)
}
