package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	"github.com/joho/godotenv"
)

func registerModelsForMigration() {
	database.RegisterModels(
		&auth.User{},
		&token.Token{},
	)
}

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

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = appConfig.JWTSecret
	}

	db, err := database.InitDB()
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		log.Error("failed to initialize database connection", "status", status, "message", msg, "error", err)
		os.Exit(1)
	}

	registerModelsForMigration()
	log.Info("📋 Registered models for database migration", "count", database.GetRegisteredModelCount())

	if err := database.RunMigrations(db); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		log.Error("failed to run database migrations", "status", status, "message", msg, "error", err)
		os.Exit(1)
	}
	log.Info("✅ Database migrations completed successfully")

	userRepo := auth.NewUserRepository(db)
	tokenRepo := token.NewTokenRepository(db)

	tokenSvc := token.NewTokenService(tokenRepo)
	emailSender := email.NewSMTPSender()
	emailSvc := email.NewEmailService(emailSender, tokenSvc)
	healthHandler := health.NewHTTPHandler(db, log)

	authSvc := auth.NewAuthService(userRepo, emailSvc, tokenSvc)

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Compress(5))

	// Initialize request middleware for enhanced request handling
	requestMiddleware := api.NewRequestMiddleware()

	router.Route("/api/v1", func(router chi.Router) {
		router.Get("/health", healthHandler.HealthHandler)
		router.Get("/health/simple", healthHandler.SimpleHealthHandler)
		router.Get("/health/ready", healthHandler.ReadinessHandler)
		router.Get("/health/live", healthHandler.LivenessHandler)

		authHandler := auth.NewHTTPHandlerWithJWT(authSvc, log, jwtSecret)
		router.Group(func(router chi.Router) {
			// Apply content-type validation middleware for all auth endpoints
			router.Use(requestMiddleware.ValidateContentType)

			router.Post("/auth/register", http.HandlerFunc(authHandler.Register))
			router.Post("/auth/verify-email", http.HandlerFunc(authHandler.VerifyEmail))
			router.Post("/auth/login", http.HandlerFunc(authHandler.Login))
			router.Post("/auth/forgot-password", http.HandlerFunc(authHandler.ForgotPassword))
			router.Post("/auth/reset-password", http.HandlerFunc(authHandler.ResetPassword))
			router.Put("/auth/update-user", http.HandlerFunc(authHandler.UpdateUser))
			router.Delete("/auth/delete-account", http.HandlerFunc(authHandler.DeleteAccount))
			router.Post("/auth/logout", http.HandlerFunc(authHandler.Logout))
		})

		tokenHandler := token.NewTokenHTTPHandler(tokenSvc, log)
		router.Group(func(router chi.Router) {
			// Apply content-type validation middleware for all token endpoints
			router.Use(requestMiddleware.ValidateContentType)

			router.Post("/tokens/generate", http.HandlerFunc(tokenHandler.GenerateToken))
			router.Post("/tokens/validate", http.HandlerFunc(tokenHandler.ValidateToken))
			router.Delete("/tokens/delete", http.HandlerFunc(tokenHandler.DeleteToken))
			router.Delete("/tokens/delete-all", http.HandlerFunc(tokenHandler.DeleteAllTokens))
		})

		emailHandler := email.NewHTTPHandler(emailSvc, log)
		router.Group(func(router chi.Router) {
			// Apply content-type validation middleware for email endpoints
			router.Use(requestMiddleware.ValidateContentType)

			router.Post("/email/send", http.HandlerFunc(emailHandler.SendEmail))
		})
	})

	server := &http.Server{
		Addr:              ":" + appConfig.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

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
	log.Info("👋 Server stopped gracefully")
}
