// Package config provides configuration management for the Keplor Core API.
// It includes environment variable loading, validation, and centralized configuration
// management with support for different environments (development, production).
//
// The package is organized into the following components:
//   - Configuration loading: Environment variable parsing and validation
//   - Configuration validation: Required field checking and format validation
//   - Environment support: Different configuration requirements per environment
//   - Singleton pattern: Thread-safe configuration loading with sync.Once
//
// Example usage:
//
//	cfg, err := config.LoadConfig()
//	if err != nil {
//	    // Handle configuration error
//	}
//	port := cfg.Port
//
// Dependencies:
//   - github.com/joho/godotenv: Environment variable loading from .env files
//   - common/errors: Error types and HTTP error handling
package config

import (
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/joho/godotenv"
)

var configOnce sync.Once

// Config holds the application configuration loaded from environment variables.
type Config struct {
	Port            string // HTTP server port
	DatabaseURL     string // PostgreSQL database connection URL
	SMTPHost        string // SMTP server hostname
	SMTPPort        string // SMTP server port
	SMTPUsername    string // SMTP authentication username
	SMTPPassword    string // SMTP authentication password
	SMTPFrom        string // Sender email address
	ShutdownTimeout int    // Graceful shutdown timeout in seconds
	JWTSecret       string // JWT signing secret
}

// parseConfigFromEnv loads and validates configuration from environment variables.
func parseConfigFromEnv() (*Config, error) {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	databaseURL := os.Getenv("DATABASE_URL")
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpUsername := os.Getenv("SMTP_USERNAME")
	smtpPassword := os.Getenv("SMTP_PASSWORD")
	smtpFrom := os.Getenv("SMTP_FROM")
	shutdownTimeoutStr := os.Getenv("SHUTDOWN_TIMEOUT")
	jwtSecret := os.Getenv("JWT_SECRET")
	environment := os.Getenv("ENV")

	missing := []string{}
	if port == "" {
		missing = append(missing, "PORT")
	}
	if databaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if smtpHost == "" {
		missing = append(missing, "SMTP_HOST")
	}
	if smtpPort == "" {
		missing = append(missing, "SMTP_PORT")
	}
	if smtpFrom == "" {
		missing = append(missing, "SMTP_FROM")
	}
	if jwtSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}

	// SMTP credentials are only required in production environments
	if environment != "development" && environment != "dev" && environment != "test" {
		if smtpUsername == "" {
			missing = append(missing, "SMTP_USERNAME")
		}
		if smtpPassword == "" {
			missing = append(missing, "SMTP_PASSWORD")
		}
	}

	if len(missing) > 0 {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "missing required environment variables: "+strings.Join(missing, ", "), nil)
	}

	if _, err := strconv.Atoi(port); err != nil {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "PORT must be a valid number", err)
	}

	if _, err := url.ParseRequestURI(databaseURL); err != nil {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "DATABASE_URL must be a valid URL", err)
	}

	shutdownTimeout := 0
	if shutdownTimeoutStr != "" {
		var err error
		shutdownTimeout, err = strconv.Atoi(shutdownTimeoutStr)
		if err != nil {
			return nil, errors.NewHTTPError(http.StatusBadRequest, "SHUTDOWN_TIMEOUT must be a valid number", err)
		}
	}

	return &Config{
		Port:            port,
		DatabaseURL:     databaseURL,
		SMTPHost:        smtpHost,
		SMTPPort:        smtpPort,
		SMTPUsername:    smtpUsername,
		SMTPPassword:    smtpPassword,
		SMTPFrom:        smtpFrom,
		ShutdownTimeout: shutdownTimeout,
		JWTSecret:       jwtSecret,
	}, nil
}

// LoadConfig loads configuration from environment variables and returns a Config instance.
// It uses a singleton pattern with sync.Once to ensure thread-safe configuration loading
// and validates all required environment variables before returning the configuration.
//
// Returns:
//   - *Config: Application configuration with all required settings
//   - error: HTTPError if required environment variables are missing or invalid
//
// Example:
//
//	cfg, err := config.LoadConfig()
//	if err != nil {
//	    // Handle configuration error
//	}
//	port := cfg.Port
func LoadConfig() (*Config, error) {
	var cfg *Config
	var err error
	configOnce.Do(func() {
		cfg, err = parseConfigFromEnv()
	})
	if err != nil {
		return nil, err
	}
	return cfg, nil
}
