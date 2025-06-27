package logger

import (
	"testing"
)

func TestStdLogger(t *testing.T) {
	logger := &StdLogger{}

	// These should not panic
	logger.Info("test info message")
	logger.Error("test error message")
}

func TestDefaultLogger(t *testing.T) {
	logger := NewDefaultLogger()

	// These should not panic
	logger.Info("test info message")
	logger.Error("test error message")
}
