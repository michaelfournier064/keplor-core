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

	config "github.com/KeplorStudios/keplor-core/config"
	authhttp "github.com/KeplorStudios/keplor-core/internal/auth/adapter/http"
	authadapter "github.com/KeplorStudios/keplor-core/internal/auth/adapter/postgres"
	authapp "github.com/KeplorStudios/keplor-core/internal/auth/app"
	"github.com/KeplorStudios/keplor-core/internal/common/database"
	"github.com/KeplorStudios/keplor-core/internal/common/email"
	"github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/KeplorStudios/keplor-core/internal/common/health"
	"github.com/KeplorStudios/keplor-core/internal/common/logger"
	cmw "github.com/KeplorStudios/keplor-core/internal/common/middleware"
	"github.com/KeplorStudios/keplor-core/internal/common/service"
	tokenhttp "github.com/KeplorStudios/keplor-core/internal/token/adapter/http"
	tokenpostgres "github.com/KeplorStudios/keplor-core/internal/token/adapter/postgres"
	tokenapp "github.com/KeplorStudios/keplor-core/internal/token/app"

	"github.com/joho/godotenv"
)

// main is the entry point for the keplor-core server.
func main() {
	// Load .env file if present
	_ = godotenv.Load()

	log := logger.NewDefaultLogger()

	cfg, err := config.LoadConfig()
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		log.Error("failed to load config", "status", status, "message", msg, "error", err)
		os.Exit(1)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = cfg.Config.JWTSecret
	}

	db, err := database.InitDB()
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		log.Error("failed to initialize GORM DB", "status", status, "message", msg, "error", err)
		os.Exit(1)
	}
	// Automated DB migrations
	if err := database.RunMigrations(db); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		log.Error("failed to run DB migrations", "status", status, "message", msg, "error", err)
		os.Exit(1)
	}

	emailSender := email.NewSMTPSender()

	userRepo := authadapter.NewAuthRepo(db)
	tokenRepo := tokenpostgres.NewGormRepository(db)
	tokenService := tokenapp.NewService(tokenRepo)

	// Use the common struct from the service package
	commonServices := &service.Service{
		TokenService: tokenService,
		EmailService: emailSender,
	}
	authSvc := authapp.NewService(userRepo, commonServices)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))
	r.Use(cmw.CORSMiddleware)
	r.Use(cmw.SecurityHeadersMiddleware)
	r.Use(cmw.RateLimitMiddleware(10, time.Minute))
	r.Use(cmw.MetricsMiddleware)

	r.Get("/metrics", cmw.PrometheusHandler().ServeHTTP)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", health.HealthHandler)

		authHandler := authhttp.NewHTTPHandlerWithJWT(authSvc, log, jwtSecret)
		r.Group(func(r chi.Router) {
			r.Post("/auth/register", cmw.BruteForceProtectionMiddleware(5, 10*time.Minute)(http.HandlerFunc(authHandler.Register)).ServeHTTP)
			r.Post("/auth/verify-email", http.HandlerFunc(authHandler.VerifyEmail))
			r.Post("/auth/login", cmw.BruteForceProtectionMiddleware(5, 10*time.Minute)(http.HandlerFunc(authHandler.Login)).ServeHTTP)
			r.Post("/auth/forgot-password", http.HandlerFunc(authHandler.ForgotPassword))
			r.Post("/auth/reset-password", http.HandlerFunc(authHandler.ResetPassword))
			r.With(cmw.JWTAuthMiddleware(jwtSecret, tokenService)).Put("/auth/update-user", http.HandlerFunc(authHandler.UpdateUser))
			r.With(cmw.JWTAuthMiddleware(jwtSecret, tokenService)).Delete("/auth/delete-account", http.HandlerFunc(authHandler.DeleteAccount))
			r.With(cmw.JWTAuthMiddleware(jwtSecret, tokenService)).Post("/auth/logout", http.HandlerFunc(authHandler.Logout))
		})

		// Token management endpoints
		tokenHandler := tokenhttp.NewHTTPHandler(tokenService, log)
		r.Group(func(r chi.Router) {
			r.With(cmw.JWTAuthMiddleware(jwtSecret, tokenService)).Post("/tokens/generate", http.HandlerFunc(tokenHandler.GenerateToken))
			r.Post("/tokens/validate", http.HandlerFunc(tokenHandler.ValidateToken))
			r.With(cmw.JWTAuthMiddleware(jwtSecret, tokenService)).Delete("/tokens/delete", http.HandlerFunc(tokenHandler.DeleteToken))
			r.With(cmw.JWTAuthMiddleware(jwtSecret, tokenService)).Delete("/tokens/delete-all", http.HandlerFunc(tokenHandler.DeleteAllTokens))
		})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Config.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("🚀  Starting keplor-core HTTP server on port %s", cfg.Config.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Wait for a signal
	sig := <-quit
	log.Info("🔌  Shutting down server due to signal: %v...", sig)
	shutdownTimeout := 5 * time.Second
	if cfg.Config.ShutdownTimeout > 0 {
		shutdownTimeout = time.Duration(cfg.Config.ShutdownTimeout) * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}
	log.Info("👋  Server stopped gracefully")
}

// All API endpoints are versioned (/api/...) and protected by rate limiting middleware.
