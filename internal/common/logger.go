// Package platform contains simple logging abstractions.
package platform

import (
	"log"

	"github.com/sirupsen/logrus"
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
	logger *logrus.Logger
}

// NewDefaultLogger returns a new DefaultLogger using logrus with JSON formatting.
func NewDefaultLogger() *DefaultLogger {
	l := logrus.New()
	l.SetFormatter(&logrus.JSONFormatter{})
	return &DefaultLogger{logger: l}
}

// Info logs informational messages using logrus.
func (l *DefaultLogger) Info(msg string, args ...interface{}) {
	l.logger.WithFields(logrus.Fields{}).Info(msg)
}

// Error logs error messages using logrus.
func (l *DefaultLogger) Error(msg string, args ...interface{}) {
	l.logger.WithFields(logrus.Fields{}).Error(msg)
}
