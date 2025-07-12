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
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/joho/godotenv"
)

var (
	cfg  *Config
	once sync.Once
)

// Config holds the application configuration loaded from environment variables.
type Config struct {
	Port            string        // HTTP server port
	DatabaseURL     string        // PostgreSQL database connection URL
	SMTPHost        string        // SMTP server hostname
	SMTPPort        string        // SMTP server port
	SMTPUsername    string        // SMTP authentication username
	SMTPPassword    string        // SMTP authentication password
	SMTPFrom        string        // Sender email address
	JWTSecret       string        // JWT signing secret
	ShutdownTimeout time.Duration // Graceful shutdown timeout
	Env             string        // Application environment (e.g. development, production)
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
	var err error
	once.Do(func() {
		cfg, err = load()
	})
	return cfg, err
}

// ListenAddr returns the fully qualified network address to bind the HTTP server.
func (c *Config) ListenAddr() string {
	return "0.0.0.0:" + c.Port
}

// IsProd determines if the current environment is production.
func (c *Config) IsProd() bool {
	return c.Env == "production"
}

// load handles internal parsing and validation of configuration fields from environment variables.
func load() (*Config, error) {
	_ = godotenv.Load()

	env := os.Getenv("ENV")
	shutdownStr := os.Getenv("SHUTDOWN_TIMEOUT")
	if shutdownStr == "" {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "missing required environment variables: SHUTDOWN_TIMEOUT", nil)
	}
	secs, err := strconv.Atoi(shutdownStr)
	if err != nil {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "SHUTDOWN_TIMEOUT must be a valid number in seconds", err)
	}

	c := &Config{
		Port:            os.Getenv("PORT"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		SMTPHost:        os.Getenv("SMTP_HOST"),
		SMTPPort:        os.Getenv("SMTP_PORT"),
		SMTPUsername:    os.Getenv("SMTP_USERNAME"),
		SMTPPassword:    os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:        os.Getenv("SMTP_FROM"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		ShutdownTimeout: time.Duration(secs) * time.Second,
		Env:             env,
	}

	if err := validate(c); err != nil {
		return nil, err
	}
	return c, nil
}

// validate performs strict validation of all required configuration fields.
func validate(c *Config) error {
	missing := []string{}
	check := func(k, v string) {
		if v == "" {
			missing = append(missing, k)
		}
	}

	// Always required fields
	check("PORT", c.Port)
	check("DATABASE_URL", c.DatabaseURL)
	check("SMTP_HOST", c.SMTPHost)
	check("SMTP_PORT", c.SMTPPort)
	check("SMTP_FROM", c.SMTPFrom)
	check("JWT_SECRET", c.JWTSecret)

	// SMTP credentials are only required in production environments
	if c.IsProd() {
		check("SMTP_USERNAME", c.SMTPUsername)
		check("SMTP_PASSWORD", c.SMTPPassword)
	}

	if len(missing) > 0 {
		return errors.NewHTTPError(http.StatusBadRequest, "missing required environment variables: "+strings.Join(missing, ", "), nil)
	}

	if _, err := strconv.Atoi(c.Port); err != nil {
		return errors.NewHTTPError(http.StatusBadRequest, "PORT must be a valid number", err)
	}
	if _, err := url.ParseRequestURI(c.DatabaseURL); err != nil {
		return errors.NewHTTPError(http.StatusBadRequest, "DATABASE_URL must be a valid URL", err)
	}
	if _, err := mail.ParseAddress(c.SMTPFrom); err != nil {
		return errors.NewHTTPError(http.StatusBadRequest, "SMTP_FROM must be a valid email address", err)
	}

	return nil
}
