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
	logger *zap.SugaredLogger
}

// NewDefaultLogger creates a new DefaultLogger using Zap with production configuration.
// It initializes the logger with JSON formatting and appropriate log levels.
func NewDefaultLogger() *DefaultLogger {
	zapLogger, _ := zap.NewProduction()
	return &DefaultLogger{logger: zapLogger.Sugar()}
}

// Info logs informational messages using Zap logger.
// It supports structured logging with key-value pairs for better observability.
func (l *DefaultLogger) Info(msg string, args ...interface{}) {
	l.logger.Infow(msg, args...)
}

// Error logs error messages using Zap logger.
// It supports structured logging with key-value pairs for better error tracking.
func (l *DefaultLogger) Error(msg string, args ...interface{}) {
	l.logger.Errorw(msg, args...)
}

// LogError logs error messages with error object using Zap logger.
// It supports structured logging with key-value pairs including the error object.
func (l *DefaultLogger) LogError(msg string, err error, args ...interface{}) {
	allArgs := append([]interface{}{"error", err}, args...)
	l.logger.Errorw(msg, allArgs...)
}
