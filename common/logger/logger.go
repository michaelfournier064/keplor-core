// Package logger provides logging functionality for the Keplor Core API.
// It includes a generic logging interface and Zap-based implementation with structured logging support.
//
// The package is organized into the following components:
//   - Logger interface: Generic logging interface for application-wide use
//   - DefaultLogger: Zap-based implementation with JSON formatting
//   - Structured logging: Key-value pair logging for better observability
//   - Error logging: Specialized error logging with error objects
//
// Example usage:
//
//	logger := logger.NewDefaultLogger()
//	logger.Info("Application started", "version", "1.0.0")
//	logger.Error("Database connection failed", "error", err)
//
// Dependencies:
//   - go.uber.org/zap: High-performance structured logging library
package logger

import (
	"go.uber.org/zap"
)

// Logger defines a generic logging interface for application logging.
// It provides methods for logging informational and error messages with structured data.
type Logger interface {
	// Info logs informational messages with optional structured data
	Info(msg string, args ...interface{})

	// Error logs error messages with optional structured data
	Error(msg string, args ...interface{})

	// LogError logs error messages with error object and optional structured data
	LogError(msg string, err error, args ...interface{})
}

// DefaultLogger implements the Logger interface using Zap logger with JSON formatting.
// It provides production-ready logging with structured data and high performance.
type DefaultLogger struct {
	logger *zap.SugaredLogger // Underlying Zap logger instance
}

// NewDefaultLogger creates a new DefaultLogger using Zap with production configuration.
//
// Returns:
//   - *DefaultLogger: Initialized logger with production configuration
//
// Example:
//
//	logger := logger.NewDefaultLogger()
//	logger.Info("Application started", "version", "1.0.0")
func NewDefaultLogger() *DefaultLogger {
	zapLogger, _ := zap.NewProduction()
	return &DefaultLogger{logger: zapLogger.Sugar()}
}

// Info logs informational messages using Zap logger.
// It supports structured logging with key-value pairs for better observability.
//
// Parameters:
//   - msg: The message to log
//   - args: Optional key-value pairs for structured logging
//
// Example:
//
//	logger.Info("User registered", "user_id", userID, "email", email)
func (l *DefaultLogger) Info(msg string, args ...interface{}) {
	l.logger.Infow(msg, args...)
}

// Error logs error messages using Zap logger.
// It supports structured logging with key-value pairs for better error tracking.
//
// Parameters:
//   - msg: The error message to log
//   - args: Optional key-value pairs for structured logging
//
// Example:
//
//	logger.Error("Database connection failed", "database", "postgres", "error", err)
func (l *DefaultLogger) Error(msg string, args ...interface{}) {
	l.logger.Errorw(msg, args...)
}

// LogError logs error messages with error object using Zap logger.
// It supports structured logging with key-value pairs including the error object.
//
// Parameters:
//   - msg: The error message to log
//   - err: The error object to include in the log
//   - args: Optional key-value pairs for structured logging
//
// Example:
//
//	logger.LogError("Failed to process request", err, "request_id", requestID)
func (l *DefaultLogger) LogError(msg string, err error, args ...interface{}) {
	allArgs := append([]interface{}{"error", err}, args...)
	l.logger.Errorw(msg, allArgs...)
}
