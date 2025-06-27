package common

import (
	"log"

	"go.uber.org/zap"
)

// Logger defines a generic logging interface for info and error messages.
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

// StdLogger logs to the standard Go logger.
type StdLogger struct{}

// Info logs informational messages using the standard logger.
func (l *StdLogger) Info(msg string, args ...interface{}) {
	log.Printf("INFO: "+msg, args...)
}

// Error logs error messages using the standard logger.
func (l *StdLogger) Error(msg string, args ...interface{}) {
	log.Printf("ERROR: "+msg, args...)
}

// DefaultLogger logs to logrus with JSON formatting.
type DefaultLogger struct {
	logger *zap.SugaredLogger
}

// NewDefaultLogger returns a new DefaultLogger using logrus with JSON formatting.
func NewDefaultLogger() *DefaultLogger {
	l, _ := zap.NewProduction()
	return &DefaultLogger{logger: l.Sugar()}
}

// Info logs informational messages using logrus.
func (l *DefaultLogger) Info(msg string, args ...interface{}) {
	l.logger.Infow(msg, args...)
}

// Error logs error messages using logrus.
func (l *DefaultLogger) Error(msg string, args ...interface{}) {
	l.logger.Errorw(msg, args...)
}
