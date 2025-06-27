package utils

import (
	"testing"
	"time"
)

func TestNowUTC(t *testing.T) {
	now := NowUTC()
	if now.IsZero() {
		t.Error("NowUTC returned zero time")
	}

	// Check that it's actually UTC
	if now.Location() != time.UTC {
		t.Error("NowUTC did not return UTC time")
	}

	// Check that it's truncated to seconds (no nanoseconds)
	if now.Nanosecond() != 0 {
		t.Error("NowUTC did not truncate to seconds")
	}
}

func TestContainsWhitespace(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"", false},
		{"hello", false},
		{"hello world", true},
		{"hello\nworld", true},
		{"hello\tworld", true},
		{"hello\rworld", true},
		{"hello world", true},
		{"hello_world", false},
		{"hello-world", false},
		{"hello.world", false},
	}

	for _, test := range tests {
		result := ContainsWhitespace(test.input)
		if result != test.expected {
			t.Errorf("ContainsWhitespace(%q) = %v, expected %v", test.input, result, test.expected)
		}
	}
}

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		email    string
		expected bool
	}{
		{"", false},
		{"invalid", false},
		{"invalid@", false},
		{"@invalid", false},
		{"invalid@invalid", false},
		{"test@example.com", true},
		{"user.name@domain.co.uk", true},
		{"user+tag@example.org", true},
		{"user@example", false},
		{"user@.com", false},
		{"user@com", false},
	}

	for _, test := range tests {
		result := IsValidEmail(test.email)
		if result != test.expected {
			t.Errorf("IsValidEmail(%q) = %v, expected %v", test.email, result, test.expected)
		}
	}
}

func TestIsValidPassword(t *testing.T) {
	tests := []struct {
		password string
		expected bool
	}{
		{"", false},
		{"short", false},
		{"1234567", false},
		{"12345678", true},
		{"password", true},
		{"pass word", false},
		{"pass\nword", false},
		{"pass\tword", false},
		{"pass\rword", false},
		{"verylongpasswordthatiswaytoolongandshouldfailvalidation", false},
		{"validpass", true},
		{"ValidPass123", true},
		{"Valid@Pass123", true},
	}

	for _, test := range tests {
		result := IsValidPassword(test.password)
		if result != test.expected {
			t.Errorf("IsValidPassword(%q) = %v, expected %v", test.password, result, test.expected)
		}
	}
}

func TestIsValidUsername(t *testing.T) {
	tests := []struct {
		username string
		expected bool
	}{
		{"", false},
		{"ab", false},
		{"abc", true},
		{"validuser", true},
		{"valid_user", true},
		{"valid-user", true},
		{"valid.user", true},
		{"valid@user", true},
		{"valid#user", true},
		{"valid$user", true},
		{"valid%user", true},
		{"valid^user", true},
		{"valid&user", true},
		{"valid*user", true},
		{"valid+user", true},
		{"valid=user", true},
		{"valid user", false},
		{"valid\nuser", false},
		{"valid\tuser", false},
		{"valid\ruser", false},
		{"verylongusernamethatistoolong", false},
		{"user123", true},
		{"123user", true},
	}

	for _, test := range tests {
		result := IsValidUsername(test.username)
		if result != test.expected {
			t.Errorf("IsValidUsername(%q) = %v, expected %v", test.username, result, test.expected)
		}
	}
}

func TestMiddlewareContextKey(t *testing.T) {
	key := MiddlewareContextKey()
	if key == nil {
		t.Error("MiddlewareContextKey returned nil")
	}

	contextKey, ok := key.(ContextKey)
	if !ok {
		t.Error("MiddlewareContextKey did not return ContextKey type")
	}

	if string(contextKey) != "user_id" {
		t.Errorf("MiddlewareContextKey returned %q, expected 'user_id'", contextKey)
	}
}

func TestMiddlewareSessionKey(t *testing.T) {
	key := MiddlewareSessionKey()
	if key == nil {
		t.Error("MiddlewareSessionKey returned nil")
	}

	contextKey, ok := key.(ContextKey)
	if !ok {
		t.Error("MiddlewareSessionKey did not return ContextKey type")
	}

	if string(contextKey) != "jti" {
		t.Errorf("MiddlewareSessionKey returned %q, expected 'jti'", contextKey)
	}
}
