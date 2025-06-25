// Package platform contains shared configuration loading helpers.
package platform

import (
	"flag"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/KeplorStudios/keplor-core/internal/common/apperr"
)

var configFlagsOnce sync.Once

// Config holds app config.
type Config struct {
	Port            string
	DatabaseURL     string
	SMTPHost        string
	SMTPPort        string
	SMTPUser        string
	SMTPPassword    string
	SMTPFrom        string
	ShutdownTimeout int
}

// LoadConfig loads config from env or flags.
func LoadConfig() (*Config, error) {
	// Support flags for local dev
	var port *string
	var dbURL *string
	configFlagsOnce.Do(func() {
		port = flag.String("port", "", "HTTP server port")
		dbURL = flag.String("db", "", "Database connection string")
		if !flag.Parsed() {
			flag.Parse()
		}
	})
	if port == nil || dbURL == nil {
		// If flags were already defined, retrieve their values
		p := flag.Lookup("port")
		d := flag.Lookup("db")
		if p != nil {
			v := p.Value.String()
			port = &v
		}
		if d != nil {
			v := d.Value.String()
			dbURL = &v
		}
	}

	// Prefer flags, then env
	finalPort := ""
	if port != nil {
		finalPort = *port
	}
	if finalPort == "" {
		finalPort = os.Getenv("PORT")
	}
	finalDB := ""
	if dbURL != nil {
		finalDB = *dbURL
	}
	if finalDB == "" {
		finalDB = os.Getenv("DATABASE_URL")
	}
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpUser := os.Getenv("SMTP_USER")
	smtpPassword := os.Getenv("SMTP_PASS")
	smtpFrom := os.Getenv("SMTP_FROM")
	shutdownTimeoutStr := os.Getenv("SHUTDOWN_TIMEOUT")
	env := os.Getenv("ENV")

	missing := []string{}
	if finalPort == "" {
		missing = append(missing, "PORT")
	}
	if finalDB == "" {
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
	// Only require SMTP_USER and SMTP_PASS if not in development
	if env != "development" && env != "dev" && env != "test" {
		if smtpUser == "" {
			missing = append(missing, "SMTP_USER")
		}
		if smtpPassword == "" {
			missing = append(missing, "SMTP_PASS")
		}
	}
	if len(missing) > 0 {
		return nil, apperr.New(apperr.CodeBadRequest, "missing required environment variables: "+strings.Join(missing, ", "), nil)
	}
	// Validate port is a number
	if _, err := strconv.Atoi(finalPort); err != nil {
		return nil, apperr.New(apperr.CodeBadRequest, "PORT must be a number", err)
	}
	// Validate DB URL
	if _, err := url.ParseRequestURI(finalDB); err != nil {
		return nil, apperr.New(apperr.CodeBadRequest, "DATABASE_URL must be a valid URL", err)
	}
	shutdownTimeout := 0
	if shutdownTimeoutStr != "" {
		var err error
		shutdownTimeout, err = strconv.Atoi(shutdownTimeoutStr)
		if err != nil {
			return nil, apperr.New(apperr.CodeBadRequest, "invalid SHUTDOWN_TIMEOUT", err)
		}
	}
	return &Config{
		Port:            finalPort,
		DatabaseURL:     finalDB,
		SMTPHost:        smtpHost,
		SMTPPort:        smtpPort,
		SMTPUser:        smtpUser,
		SMTPPassword:    smtpPassword,
		SMTPFrom:        smtpFrom,
		ShutdownTimeout: shutdownTimeout,
	}, nil
}
